#include "textflag.h"

// func parseAndCountAsm(buf *byte, n int, counts *[1024]int, unique *int, maxID *int) int
//
// Unrolls 1-3 digit parsing (guaranteed < 1024) without bounds checks.
// Falls back to Go at the token offset if any token is negative, invalid, or >= 1024.
TEXT ·parseAndCountAsm(SB), NOSPLIT, $0-48
	MOVQ buf+0(FP), SI
	MOVQ n+8(FP), CX
	MOVQ counts+16(FP), DI
	MOVQ SI, R11
	LEAQ (SI)(CX*1), R8

	MOVQ unique+24(FP), AX
	MOVQ (AX), R9
	MOVQ maxID+32(FP), AX
	MOVQ (AX), R10

skip_ws:
	CMPQ    SI, R8
	JAE     done_ok
	MOVBLZX (SI), AX
	CMPB    AL, $32
	JA      parse_num
	INCQ    SI
	JMP     skip_ws

parse_num:
	MOVQ SI, BX
	SUBB $'0', AL
	CMPB AL, $9
	JA   bail_out
	MOVQ AX, DX
	INCQ SI
	CMPQ SI, R8
	JAE  store_val

	// Digit 2 (max 99 < 1024)
	MOVBLZX (SI), AX
	CMPB    AL, $32
	JBE     store_val
	SUBB    $'0', AL
	CMPB    AL, $9
	JA      bail_out
	LEAQ    (DX)(DX*4), DX
	LEAQ    (AX)(DX*2), DX
	INCQ    SI
	CMPQ    SI, R8
	JAE     store_val

	// Digit 3 (max 999 < 1024)
	MOVBLZX (SI), AX
	CMPB    AL, $32
	JBE     store_val
	SUBB    $'0', AL
	CMPB    AL, $9
	JA      bail_out
	LEAQ    (DX)(DX*4), DX
	LEAQ    (AX)(DX*2), DX
	INCQ    SI

digit_loop:
	CMPQ    SI, R8
	JAE     store_val
	MOVBLZX (SI), AX
	CMPB    AL, $32
	JBE     store_val
	SUBB    $'0', AL
	CMPB    AL, $9
	JA      bail_out
	LEAQ    (DX)(DX*4), DX
	LEAQ    (AX)(DX*2), DX
	CMPQ    DX, $1024
	JAE     bail_out
	INCQ    SI
	JMP     digit_loop

store_val:
	MOVQ  (DI)(DX*8), CX
	TESTQ CX, CX
	JNZ   inc_only
	INCQ  R9
	CMPQ  DX, R10
	JLE   inc_only
	MOVQ  DX, R10

inc_only:
	INCQ CX
	MOVQ CX, (DI)(DX*8)
	JMP  skip_ws

done_ok:
	MOVQ unique+24(FP), AX
	MOVQ R9, (AX)
	MOVQ maxID+32(FP), AX
	MOVQ R10, (AX)
	MOVQ $-1, ret+40(FP)
	RET

bail_out:
	MOVQ unique+24(FP), AX
	MOVQ R9, (AX)
	MOVQ maxID+32(FP), AX
	MOVQ R10, (AX)
	SUBQ R11, BX
	MOVQ BX, ret+40(FP)
	RET
