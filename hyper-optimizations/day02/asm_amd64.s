#include "textflag.h"

// func part1Asm(buf *byte, n int, table *int8) (int64, int)
//
// Breaks the loop-carried dependency of Part 1 by noting that step i depends
// only on (buf[i-1], buf[i]). Processes 32 transitions in parallel using AVX2
// (VPSRLW + VPAND + VPSHUFB + VPCMPEQB validation + branchless VPSUBB/VPADDB +
// VPSADBW horizontal sum). Falls back to scalar tail for < 32 remaining bytes.
TEXT ·part1Asm(SB), NOSPLIT, $0-40
	MOVQ buf+0(FP), SI
	MOVQ n+8(FP), CX
	MOVQ table+16(FP), DI
	MOVQ SI, R11
	LEAQ (SI)(CX*1), R8
	XORQ R9, R9   // pos = 0 ('r')
	XORQ R10, R10 // total = 0

	TESTQ CX, CX
	JZ    p1_done

	// Handle byte 0 so -1(SI) is always valid for the AVX2 loop.
	MOVBLZX (SI), AX
	MOVBQSX (DI)(AX*1), AX
	TESTQ   AX, AX
	JS      p1_bail
	MOVQ    AX, CX
	TESTQ   CX, CX
	LEAQ    6(CX), DX
	CMOVQLE DX, CX
	ADDQ    CX, R10
	MOVQ    AX, R9
	INCQ    SI

	// Need at least 32 bytes remaining for AVX2.
	MOVQ R8, AX
	SUBQ SI, AX
	CMPQ AX, $32
	JB   p1_scalar

	LEAQ -32(R8), R12

	// Constants for (b >> 2) & 7 -> color index and expected ASCII validation.
	// idx 0:'b'(4), 1:'g'(3), 2:inv(0), 3:'o'(1), 4:'r'(0), 5:'v'(5), 6:'y'(2), 7:inv(0)
	MOVQ         $0x0002050001000304, AX
	MOVQ         AX, X0
	VPBROADCASTQ X0, Y0 // Y0 = color index LUT

	MOVQ         $0x007976726f006762, AX
	MOVQ         AX, X1
	VPBROADCASTQ X1, Y1 // Y1 = expected ASCII LUT

	MOVL         $0x07070707, AX
	MOVD         AX, X2
	VPBROADCASTB X2, Y2 // Y2 = mask 0x07

	MOVL         $0x06060606, AX
	MOVD         AX, X3
	VPBROADCASTB X3, Y3 // Y3 = constant 6

	VPXOR Y4, Y4, Y4 // Y4 = 0
	VPXOR Y5, Y5, Y5 // Y5 = uint64 total accumulator

p1_avx:
	CMPQ SI, R12
	JA   p1_avx_end

	VMOVDQU (SI), Y6    // curr bytes
	VMOVDQU -1(SI), Y7  // prev bytes

	// Map curr bytes to (b>>2)&7, validate against Y1, and lookup color 0..5.
	VPSRLW    $2, Y6, Y8
	VPAND     Y2, Y8, Y8
	VPSHUFB   Y8, Y1, Y9
	VPCMPEQB  Y6, Y9, Y9
	VPMOVMSKB Y9, AX
	CMPL      AX, $-1
	JNE       p1_avx_bail
	VPSHUFB   Y8, Y0, Y8 // Y8 = curr color 0..5

	// Map prev bytes to color 0..5 (already validated except possibly at bail).
	VPSRLW  $2, Y7, Y10
	VPAND   Y2, Y10, Y10
	VPSHUFB Y10, Y0, Y10 // Y10 = prev color 0..5

	// step = curr - prev; if step <= 0 { step += 6 }
	VPSUBB   Y10, Y8, Y11    // Y11 = curr - prev (-5..5)
	VPCMPGTB Y4, Y11, Y12    // Y12 = 0xFF where step > 0
	VPANDN   Y3, Y12, Y12    // Y12 = 6 where step <= 0
	VPADDB   Y12, Y11, Y11   // Y11 = 1..6

	VPSADBW Y4, Y11, Y11
	VPADDQ  Y11, Y5, Y5

	ADDQ $32, SI
	JMP  p1_avx

p1_avx_end:
	// Reduce Y5 into R10 and sync pos = colorIndex[*(SI-1)].
	VEXTRACTI128 $1, Y5, X6
	VPADDQ       X5, X6, X6
	VPSRLDQ      $8, X6, X5
	VPADDQ       X5, X6, X6
	MOVQ         X6, AX
	ADDQ         AX, R10
	VZEROUPPER

	MOVBLZX -1(SI), AX
	MOVBQSX (DI)(AX*1), R9

p1_scalar:
	CMPQ    SI, R8
	JAE     p1_done
	MOVBLZX (SI), AX
	MOVBQSX (DI)(AX*1), AX
	TESTQ   AX, AX
	JS      p1_bail
	MOVQ    AX, CX
	SUBQ    R9, CX
	LEAQ    6(CX), DX
	CMOVQLE DX, CX
	ADDQ    CX, R10
	MOVQ    AX, R9
	INCQ    SI
	JMP     p1_scalar

p1_done:
	MOVQ R10, ret+24(FP)
	MOVQ $-1, ret1+32(FP)
	RET

p1_avx_bail:
	VZEROUPPER

p1_bail:
	SUBQ R11, SI
	MOVQ $0, ret+24(FP)
	MOVQ SI, ret1+32(FP)
	RET

// func countColorsAVX2(buf *byte, n int, counts *[6]int) int
//
// Counts 'r','o','y','g','b','v' in 32-byte AVX2 chunks. Returns the number
// of bytes consumed (a multiple of 32), or 0 if any chunk contains a non-color
// byte so Go can handle whitespace/errors cleanly.
TEXT ·countColorsAVX2(SB), NOSPLIT, $0-32
	MOVQ buf+0(FP), SI
	MOVQ n+8(FP), CX
	MOVQ counts+16(FP), DI

	CMPQ CX, $32
	JB   avx_none

	MOVQ SI, R11
	LEAQ (SI)(CX*1), R8
	LEAQ -32(R8), R12

	// Broadcast target color bytes to Y0..Y5
	MOVL         $0x72727272, AX // 'r'
	MOVD         AX, X0
	VPBROADCASTB X0, Y0
	MOVL         $0x6f6f6f6f, AX // 'o'
	MOVD         AX, X1
	VPBROADCASTB X1, Y1
	MOVL         $0x79797979, AX // 'y'
	MOVD         AX, X2
	VPBROADCASTB X2, Y2
	MOVL         $0x67676767, AX // 'g'
	MOVD         AX, X3
	VPBROADCASTB X3, Y3
	MOVL         $0x62626262, AX // 'b'
	MOVD         AX, X4
	VPBROADCASTB X4, Y4
	MOVL         $0x76767676, AX // 'v'
	MOVD         AX, X5
	VPBROADCASTB X5, Y5

	VPXOR Y6, Y6, Y6

avx_outer:
	CMPQ  SI, R12
	JA    avx_done
	VPXOR Y8, Y8, Y8
	VPXOR Y9, Y9, Y9
	VPXOR Y10, Y10, Y10
	VPXOR Y11, Y11, Y11
	VPXOR Y12, Y12, Y12
	VPXOR Y13, Y13, Y13
	MOVQ  $255, R9 // max iterations before uint8 lane overflow

avx_inner:
	CMPQ    SI, R12
	JA      avx_flush
	VMOVDQU (SI), Y7

	VPCMPEQB Y0, Y7, Y14
	VPSUBB   Y14, Y8, Y8

	VPCMPEQB Y1, Y7, Y15
	VPSUBB   Y15, Y9, Y9
	VPOR     Y14, Y15, Y14

	VPCMPEQB Y2, Y7, Y15
	VPSUBB   Y15, Y10, Y10
	VPOR     Y14, Y15, Y14

	VPCMPEQB Y3, Y7, Y15
	VPSUBB   Y15, Y11, Y11
	VPOR     Y14, Y15, Y14

	VPCMPEQB Y4, Y7, Y15
	VPSUBB   Y15, Y12, Y12
	VPOR     Y14, Y15, Y14

	VPCMPEQB Y5, Y7, Y15
	VPSUBB   Y15, Y13, Y13
	VPOR     Y14, Y15, Y14

	VPMOVMSKB Y14, AX
	CMPL      AX, $-1
	JNE       avx_bail

	ADDQ $32, SI
	DECQ R9
	JNZ  avx_inner

avx_flush:
	// Horizontal sum of each 32-byte accumulator into counts[0..5]
	VPSADBW      Y6, Y8, Y14
	VEXTRACTI128 $1, Y14, X15
	VPADDQ       X14, X15, X15
	VPSRLDQ      $8, X15, X14
	VPADDQ       X14, X15, X15
	MOVQ         X15, AX
	ADDQ         AX, 0(DI)

	VPSADBW      Y6, Y9, Y14
	VEXTRACTI128 $1, Y14, X15
	VPADDQ       X14, X15, X15
	VPSRLDQ      $8, X15, X14
	VPADDQ       X14, X15, X15
	MOVQ         X15, AX
	ADDQ         AX, 8(DI)

	VPSADBW      Y6, Y10, Y14
	VEXTRACTI128 $1, Y14, X15
	VPADDQ       X14, X15, X15
	VPSRLDQ      $8, X15, X14
	VPADDQ       X14, X15, X15
	MOVQ         X15, AX
	ADDQ         AX, 16(DI)

	VPSADBW      Y6, Y11, Y14
	VEXTRACTI128 $1, Y14, X15
	VPADDQ       X14, X15, X15
	VPSRLDQ      $8, X15, X14
	VPADDQ       X14, X15, X15
	MOVQ         X15, AX
	ADDQ         AX, 24(DI)

	VPSADBW      Y6, Y12, Y14
	VEXTRACTI128 $1, Y14, X15
	VPADDQ       X14, X15, X15
	VPSRLDQ      $8, X15, X14
	VPADDQ       X14, X15, X15
	MOVQ         X15, AX
	ADDQ         AX, 32(DI)

	VPSADBW      Y6, Y13, Y14
	VEXTRACTI128 $1, Y14, X15
	VPADDQ       X14, X15, X15
	VPSRLDQ      $8, X15, X14
	VPADDQ       X14, X15, X15
	MOVQ         X15, AX
	ADDQ         AX, 40(DI)

	JMP avx_outer

avx_done:
	VZEROUPPER
	SUBQ R11, SI
	MOVQ SI, ret+24(FP)
	RET

avx_bail:
	VZEROUPPER
	MOVQ $0, 0(DI)
	MOVQ $0, 8(DI)
	MOVQ $0, 16(DI)
	MOVQ $0, 24(DI)
	MOVQ $0, 32(DI)
	MOVQ $0, 40(DI)

avx_none:
	MOVQ $0, ret+24(FP)
	RET
