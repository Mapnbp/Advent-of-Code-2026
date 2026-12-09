#include "textflag.h"

// func extractRowColsAVX2(row *byte, width int, out *int32) int
//
// Scans a grid row using 32-byte AVX2 comparisons against '#' and extracts
// matching column indices into out. Returns the number of trees found.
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
	BSFL  AX, DX
	ADDL  R9, DX
	MOVL  DX, (DI)(R8*4)
	INCQ  R8
	LEAL  -1(AX), BX
	ANDL  BX, AX
	JNZ   ext_bitloop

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
//
// Counts axis-aligned squares whose top edge lies on row r1 without Go bounds checks.
TEXT ·countLightRowAsm(SB), NOSPLIT, $0-56
	MOVQ input+0(FP), SI
	MOVQ r1+8(FP), R8
	MOVQ row1+16(FP), DI
	MOVQ rowLen+24(FP), R9
	MOVQ height+32(FP), R10
	MOVQ stride+40(FP), R11

	XORQ AX, AX // total = 0
	XORQ BX, BX // i = 0

clr_outer:
	CMPQ    BX, R9
	JAE     clr_done
	MOVLQSX (DI)(BX*4), CX // c1 = row1[i]
	LEAQ    1(BX), DX      // j = i + 1

clr_inner:
	CMPQ    DX, R9
	JAE     clr_next_i
	MOVLQSX (DI)(DX*4), R12 // c2 = row1[j]
	MOVQ    R12, R13
	SUBQ    CX, R13         // side = c2 - c1
	ADDQ    R8, R13         // rBottom = r1 + side
	CMPQ    R13, R10
	JAE     clr_next_i      // sorted columns -> early break

	IMULQ R11, R13
	ADDQ  SI, R13           // bottomRowPtr = input + rBottom*stride
	CMPB  (R13)(CX*1), $'#'
	JNE   clr_next_j
	CMPB  (R13)(R12*1), $'#'
	JNE   clr_next_j
	INCQ  AX

clr_next_j:
	INCQ DX
	JMP  clr_inner

clr_next_i:
	INCQ BX
	JMP  clr_outer

clr_done:
	MOVQ AX, ret+48(FP)
	RET

// func part2RangeAsm(input *byte, stride int, height int, trees *uint64, n int, start int, step int) int64
//
// Counts rotated and grid-aligned squares for packed (r<<32 | c) tree coordinates
// in strided order [start, start+step, ...) without Go bounds checks.
TEXT ·part2RangeAsm(SB), NOSPLIT, $0-64
	MOVQ input+0(FP), SI
	MOVQ stride+8(FP), R11
	MOVQ height+16(FP), R10
	MOVQ trees+24(FP), DI
	MOVQ n+32(FP), R9
	MOVQ start+40(FP), BX
	MOVQ step+48(FP), R12

	XORQ AX, AX // total = 0

p2_outer:
	CMPQ BX, R9
	JAE  p2_done

	MOVQ    (DI)(BX*8), CX // packed1 = (r1<<32) | c1
	MOVLQZX CX, R13        // c1
	SHRQ    $32, CX        // r1

	// maxR2 = min(height-1, r1+c1)
	LEAQ -1(R10), R14
	LEAQ (CX)(R13*1), R15
	CMPQ R15, R14
	CMOVQLT R15, R14 // R14 = maxR2

	LEAQ 1(BX), DX // j = i + 1

p2_inner:
	CMPQ DX, R9
	JAE  p2_next_i

	MOVQ    (DI)(DX*8), R15 // packed2 = (r2<<32) | c2
	MOVLQZX R15, R8         // c2
	SHRQ    $32, R15        // r2

	CMPQ R15, R14
	JA   p2_next_i // r2 > maxR2 -> break

	// dc = c2 - c1; need dc > 0 and r2 + dc < height
	SUBQ R13, R8 // R8 = dc
	JLE  p2_next_j

	LEAQ (R15)(R8*1), BP // rD = r2 + dc
	CMPQ BP, R10
	JAE  p2_next_j

	SUBQ CX, R15  // dr = r2 - r1
	NEGQ R15
	ADDQ R13, R15 // cC = c1 - dr

	IMULQ R11, BP
	ADDQ  SI, BP  // bottomD = input + rD*stride
	ADDQ  R8, R15 // cD = cC + dc
	CMPB  (BP)(R15*1), $'#'
	JNE   p2_next_j

	SUBQ  R8, R15       // cC
	LEAQ  (CX)(R8*1), BP // rC = r1 + dc
	IMULQ R11, BP
	ADDQ  SI, BP        // bottomC = input + rC*stride
	CMPB  (BP)(R15*1), $'#'
	JNE   p2_next_j

	INCQ AX
	INCQ DX
	JMP  p2_inner

p2_next_j:
	INCQ DX
	JMP  p2_inner

p2_next_i:
	ADDQ R12, BX
	JMP  p2_outer

p2_done:
	MOVQ AX, ret+56(FP)
	RET
