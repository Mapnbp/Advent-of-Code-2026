#include "textflag.h"

// func extractRowColsAVX2(row *byte, width int, out *int32) int
TEXT ·extractRowColsAVX2(SB), NOSPLIT, $0-32
	MOVQ row+0(FP), SI
	MOVQ width+8(FP), CX
	MOVQ out+16(FP), DI

	XORQ R8, R8  // count = 0
	XORQ R9, R9  // colBase = 0
	MOVQ CX, R10 // remaining

	CMPQ R10, $32
	JB   ext_scalar

	MOVL         $0x23232323, AX // '#'
	MOVD         AX, X0
	VPBROADCASTB X0, Y0

ext_avx:
	CMPQ      R10, $32
	JB        ext_avx_done
	VMOVDQU   (SI), Y1
	VPCMPEQB  Y0, Y1, Y2
	VPMOVMSKB Y2, AX
	TESTL     AX, AX
	JZ        ext_next32

ext_bitloop:
	BSFL AX, DX
	ADDL R9, DX
	MOVL DX, (DI)(R8*4)
	INCQ R8
	LEAL -1(AX), BX
	ANDL BX, AX
	JNZ  ext_bitloop

ext_next32:
	ADDQ $32, SI
	ADDQ $32, R9
	SUBQ $32, R10
	JMP  ext_avx

ext_avx_done:
	VZEROUPPER

ext_scalar:
	TESTQ R10, R10
	JZ    ext_done
	CMPB  (SI), $'#'
	JNE   ext_scalar_next
	MOVL  R9, (DI)(R8*4)
	INCQ  R8

ext_scalar_next:
	INCQ SI
	INCQ R9
	DECQ R10
	JMP  ext_scalar

ext_done:
	MOVQ R8, ret+24(FP)
	RET

// func countLightRowAsm(input *byte, r1 int, row1 *int32, rowLen int, height int, stride int) int64
TEXT ·countLightRowAsm(SB), NOSPLIT, $0-56
	MOVQ input+0(FP), SI
	MOVQ r1+8(FP), R8
	MOVQ row1+16(FP), DI
	MOVQ rowLen+24(FP), R9
	MOVQ height+32(FP), R10
	MOVQ stride+40(FP), R11

	XORQ AX, AX // total = 0
	XORQ BX, BX // i = 0

clb_outer:
	CMPQ    BX, R9
	JAE     clb_done
	MOVLQSX (DI)(BX*4), CX // c1 = row1[i]
	LEAQ    1(BX), DX      // j = i + 1

clb_inner:
	CMPQ    DX, R9
	JAE     clb_next_i
	MOVLQSX (DI)(DX*4), R12 // c2 = row1[j]
	MOVQ    R12, R13
	SUBQ    CX, R13         // side = c2 - c1
	ADDQ    R8, R13         // rBottom = r1 + side
	CMPQ    R13, R10
	JAE     clb_next_i

	IMULQ R11, R13
	ADDQ  SI, R13
	CMPB  (R13)(CX*1), $'#'
	JNE   clb_next_j
	CMPB  (R13)(R12*1), $'#'
	JNE   clb_next_j
	INCQ  AX

clb_next_j:
	INCQ DX
	JMP  clb_inner

clb_next_i:
	INCQ BX
	JMP  clb_outer

clb_done:
	MOVQ AX, ret+48(FP)
	RET

// func packRowBitsAVX2(row *byte, width int, bitsOut *uint64) int
//
// Packs '#' positions of a row (up to 256 columns) into 4 uint64 words
// using 32-byte AVX2 comparisons without extracting column indices.
TEXT ·packRowBitsAVX2(SB), NOSPLIT, $0-32
	MOVQ row+0(FP), SI
	MOVQ width+8(FP), CX
	MOVQ bitsOut+16(FP), DI

	MOVQ $0, 0(DI)
	MOVQ $0, 8(DI)
	MOVQ $0, 16(DI)
	MOVQ $0, 24(DI)

	XORQ R8, R8 // colBase = 0
	CMPQ CX, $32
	JB   prb_scalar

	MOVL         $0x23232323, AX // '#'
	MOVD         AX, X0
	VPBROADCASTB X0, Y0

prb_avx:
	CMPQ      CX, $32
	JB        prb_avx_done
	VMOVDQU   (SI), Y1
	VPCMPEQB  Y0, Y1, Y2
	VPMOVMSKB Y2, AX
	MOVQ      R8, DX
	SHRQ      $3, DX
	MOVL      AX, (DI)(DX*1)
	ADDQ      $32, SI
	ADDQ      $32, R8
	SUBQ      $32, CX
	JMP       prb_avx

prb_avx_done:
	VZEROUPPER

prb_scalar:
	TESTQ CX, CX
	JZ    prb_done
	CMPB  (SI), $'#'
	JNE   prb_scalar_next
	MOVQ  R8, DX
	SHRQ  $6, DX
	MOVQ  $1, AX
	MOVQ  CX, R9
	MOVQ  R8, CX
	ANDQ  $63, CX
	SHLQ  CX, AX
	MOVQ  R9, CX
	ORQ   AX, (DI)(DX*8)

prb_scalar_next:
	INCQ SI
	INCQ R8
	DECQ CX
	JMP  prb_scalar

prb_done:
	MOVQ $0, ret+24(FP)
	RET

// func part2BitmaskAsm(gridBits *uint64, input *byte, stride int, height int, width int) int64
//
// Iterates only over set bits in gridBits and masks each lower row r2 to the exact
// valid column range (c1, min(width-1, c1 + height - 1 - r2)].
// Uses stack locals for outer loop state so all 16 GP registers remain available.
TEXT ·part2BitmaskAsm(SB), NOSPLIT, $48-48
	// Stack locals:
	// 0(SP): r1
	// 8(SP): w1
	// 16(SP): word1
	// 24(SP): maxR2
	// 32(SP): c1
	// 40(SP): total
	MOVQ $0, 40(SP)
	MOVQ $0, 0(SP) // r1 = 0

p2m_r1:
	MOVQ 0(SP), R8
	MOVQ height+24(FP), R10
	CMPQ R8, R10
	JAE  p2m_done

	MOVQ $0, 8(SP) // w1 = 0

p2m_w1:
	MOVQ 8(SP), R9
	CMPQ R9, $4
	JAE  p2m_next_r1

	// word1 = gridBits[r1*4 + w1]
	MOVQ gridBits+0(FP), SI
	MOVQ 0(SP), AX
	SHLQ $2, AX
	ADDQ R9, AX
	MOVQ (SI)(AX*8), AX
	TESTQ AX, AX
	JZ   p2m_next_w1
	MOVQ AX, 16(SP)

p2m_c1:
	MOVQ 16(SP), AX
	TESTQ AX, AX
	JZ   p2m_next_w1
	BSFQ AX, CX        // bit1
	LEAQ -1(AX), DX
	ANDQ DX, AX
	MOVQ AX, 16(SP)    // word1 &= word1 - 1

	MOVQ 8(SP), R9
	SHLQ $6, R9
	ADDQ CX, R9        // c1 = (w1 << 6) + bit1
	MOVQ R9, 32(SP)

	// maxR2 = min(height-1, r1 + c1)
	MOVQ height+24(FP), R10
	LEAQ -1(R10), R14
	MOVQ 0(SP), R8
	ADDQ R9, R8
	CMPQ R8, R14
	CMOVQLT R8, R14
	MOVQ R14, 24(SP)

	MOVQ 0(SP), R8 // r2 = r1
	MOVQ 40(SP), AX // total in AX during r2 loop

p2m_r2:
	CMPQ R8, 24(SP)
	JA   p2m_end_c1

	// loBit = c1 + 1; hiBit = min(width-1, c1 + height - 1 - r2)
	MOVQ 32(SP), R13 // c1
	LEAQ 1(R13), R11 // loBit = c1 + 1

	MOVQ width+32(FP), R12
	DECQ R12               // width - 1
	MOVQ height+24(FP), R14
	DECQ R14
	SUBQ R8, R14
	ADDQ R13, R14          // c1 + height - 1 - r2
	CMPQ R14, R12
	CMOVQGT R12, R14       // hiBit

	CMPQ R11, R14
	JA   p2m_next_r2

	MOVQ R11, BX
	SHRQ $6, BX // w = wStart = loBit >> 6
	MOVQ R14, DX
	SHRQ $6, DX // wEnd = hiBit >> 6

p2m_w2:
	CMPQ BX, DX
	JA   p2m_next_r2

	// word = gridBits[r2*4 + w]
	MOVQ gridBits+0(FP), SI
	MOVQ R8, CX
	SHLQ $2, CX
	ADDQ BX, CX
	MOVQ (SI)(CX*8), R15

	// Apply start mask if w == wStart
	MOVQ R11, CX
	SHRQ $6, CX
	CMPQ BX, CX
	JNE  p2m_no_lo
	MOVQ R11, CX
	ANDQ $63, CX
	MOVQ $-1, BP
	SHLQ CX, BP
	ANDQ BP, R15

p2m_no_lo:
	// Apply end mask if w == wEnd
	CMPQ BX, DX
	JNE  p2m_no_hi
	MOVQ $63, CX
	MOVQ R14, BP
	ANDQ $63, BP
	SUBQ BP, CX
	MOVQ $-1, BP
	SHRQ CX, BP
	ANDQ BP, R15

p2m_no_hi:
	TESTQ R15, R15
	JZ    p2m_next_w2

	// Precompute dr = r2 - r1 in R9, cC = c1 - dr in R12
	MOVQ R8, R9
	SUBQ 0(SP), R9  // dr = r2 - r1
	MOVQ R13, R12
	SUBQ R9, R12    // cC = c1 - dr

	MOVQ input+8(FP), SI
	MOVQ stride+16(FP), R9

p2m_c2:
	BSFQ R15, CX
	LEAQ -1(R15), BP
	ANDQ BP, R15

	MOVQ BX, R14
	SHLQ $6, R14
	ADDQ CX, R14 // c2 = (w << 6) + bit2
	MOVQ R14, CX
	SUBQ R13, CX // dc = c2 - c1

	// Check D = (r2 + dc, cC + dc) and C = (r1 + dc, cC)
	LEAQ  (R8)(CX*1), BP
	IMULQ R9, BP
	ADDQ  SI, BP
	LEAQ  (R12)(CX*1), R14
	CMPB  (BP)(R14*1), $'#'
	JNE   p2m_c2_next

	MOVQ  0(SP), BP
	ADDQ  CX, BP
	IMULQ R9, BP
	ADDQ  SI, BP
	CMPB  (BP)(R12*1), $'#'
	JNE   p2m_c2_next

	INCQ AX

p2m_c2_next:
	TESTQ R15, R15
	JNZ   p2m_c2

p2m_next_w2:
	INCQ BX
	JMP  p2m_w2

p2m_next_r2:
	INCQ R8
	JMP  p2m_r2

p2m_end_c1:
	MOVQ AX, 40(SP)
	JMP  p2m_c1

p2m_next_w1:
	INCQ 8(SP)
	JMP  p2m_w1

p2m_next_r1:
	INCQ 0(SP)
	JMP  p2m_r1

p2m_done:
	MOVQ 40(SP), AX
	MOVQ AX, ret+40(FP)
	RET
