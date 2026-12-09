#include "textflag.h"

// func part1Asm(input *byte, inputLen int, lut *uint8) int64
//
// Single-pass branchless-LUT + 1-register SWAR solver for Part 1.
// For lines of length <= 8 (100% of real AoC input), all 6 color bitmasks live
// inside a single 64-bit register R8 (1 byte per color, byte 7 dummy for '?').
// Period checks p=1..7 use branchless SWAR shift-folding + POPCNT disjointness
// with zero stack traffic and zero per-color branches.
// Lines of length 9..64 seamlessly spill into an 8-word (1 L1d cache line) stack
// buffer without leaving assembly. Lines > 64 or invalid bytes return -1 for Go NTT fallback.
TEXT ·part1Asm(SB), NOSPLIT, $80-32
	// Stack locals:
	//  0(SP)..56(SP): masks[0..7] uint64 (used only when lineLen > 8; index 7 is dummy for '?')
	// 64(SP): total int64 (also kept in R15 during fast-path)
	// 72(SP): lineLen (used only when lineLen > 8)
	MOVQ input+0(FP), SI
	MOVQ inputLen+8(FP), DI
	ADDQ SI, DI          // DI = end pointer
	MOVQ lut+16(FP), R14 // R14 = &part1ShiftLUT[0]
	XORQ R15, R15        // R15 = total
	MOVQ $0x0000FFFFFFFFFFFF, R13

p1_line_start:
	CMPQ SI, DI
	JAE  p1_done

	XORQ R8, R8 // SWAR 6-color bitmasks (bytes 0..5) + dummy byte 7
	XORQ BX, BX // pos = 0

p1_fast_char:
	CMPQ    SI, DI
	JAE     p1_fast_end
	MOVBLZX (SI), AX
	MOVBLZX (R14)(AX*1), CX // shift: 0,8,16,24,32,40,56('?'), 64('\n'), 65('\r'), 255(invalid)
	CMPQ    CX, $64
	JAE     p1_fast_special

	CMPQ BX, $8
	JAE  p1_spill_to_64 // line > 8 bytes -> spill R8 to stack and continue

	ADDQ BX, CX
	BTSQ CX, R8 // R8 |= 1 << (colorShift + pos)  -- branchless!
	INCQ SI
	INCQ BX
	JMP  p1_fast_char

p1_fast_special:
	CMPQ CX, $64 // '\n'
	JE   p1_fast_nl
	CMPQ CX, $65 // '\r'
	JNE  p1_fallback
	INCQ SI
	CMPQ SI, DI
	JAE  p1_fast_end
	CMPB (SI), $'\n'
	JNE  p1_fast_end
	INCQ SI
	JMP  p1_fast_end

p1_fast_nl:
	INCQ SI

p1_fast_end:
	TESTQ BX, BX
	JZ    p1_fallback // empty line -> Go error

	// Mask off dummy byte 7 ('?').
	ANDQ R13, R8

	// --- Test p = 1: <= 1 distinct color ---
	// All set bits of R8 lie in a single byte iff R8 == 0 or (BSF(R8) ^ BSR(R8)) < 8.
	TESTQ R8, R8
	JZ    p1_add_1
	BSFQ  R8, CX
	BSRQ  R8, DX
	XORQ  DX, CX
	CMPQ  CX, $8
	JAE   p1_try_p2
p1_add_1:
	INCQ R15 // p = 1
	JMP  p1_line_start

p1_try_p2:
	CMPQ BX, $2
	JBE  p1_add_n
	MOVQ R8, AX
	MOVQ AX, DX
	SHRQ $2, DX
	MOVQ $0x00003F3F3F3F3F3F, CX
	ANDQ CX, DX
	ORQ  DX, AX
	MOVQ AX, DX
	SHRQ $4, DX
	MOVQ $0x00000F0F0F0F0F0F, CX
	ANDQ CX, DX
	ORQ  DX, AX
	MOVQ $0x0000030303030303, CX
	ANDQ CX, AX
	POPCNTQ AX, DX
	MOVQ    AX, CX
	SHRQ    $24, CX
	ORQ     AX, CX
	MOVQ    CX, R9
	SHRQ    $8, R9
	MOVQ    CX, R10
	SHRQ    $16, R10
	ORQ     R9, CX
	ORQ     R10, CX
	ANDQ    $0xFF, CX
	POPCNTQ CX, CX
	CMPQ    DX, CX
	JNE     p1_try_p3
	ADDQ    $2, R15
	JMP     p1_line_start

p1_try_p3:
	CMPQ BX, $3
	JBE  p1_add_n
	MOVQ R8, AX
	MOVQ AX, DX
	SHRQ $3, DX
	MOVQ $0x00001F1F1F1F1F1F, CX
	ANDQ CX, DX
	ORQ  DX, AX
	MOVQ AX, DX
	SHRQ $6, DX
	MOVQ $0x0000030303030303, CX
	ANDQ CX, DX
	ORQ  DX, AX
	MOVQ $0x0000070707070707, CX
	ANDQ CX, AX
	POPCNTQ AX, DX
	MOVQ    AX, CX
	SHRQ    $24, CX
	ORQ     AX, CX
	MOVQ    CX, R9
	SHRQ    $8, R9
	MOVQ    CX, R10
	SHRQ    $16, R10
	ORQ     R9, CX
	ORQ     R10, CX
	ANDQ    $0xFF, CX
	POPCNTQ CX, CX
	CMPQ    DX, CX
	JNE     p1_try_p4
	ADDQ    $3, R15
	JMP     p1_line_start

p1_try_p4:
	CMPQ BX, $4
	JBE  p1_add_n
	MOVQ R8, AX
	MOVQ AX, DX
	SHRQ $4, DX
	MOVQ $0x00000F0F0F0F0F0F, CX
	ANDQ CX, DX
	ORQ  DX, AX
	ANDQ CX, AX
	POPCNTQ AX, DX
	MOVQ    AX, CX
	SHRQ    $24, CX
	ORQ     AX, CX
	MOVQ    CX, R9
	SHRQ    $8, R9
	MOVQ    CX, R10
	SHRQ    $16, R10
	ORQ     R9, CX
	ORQ     R10, CX
	ANDQ    $0xFF, CX
	POPCNTQ CX, CX
	CMPQ    DX, CX
	JNE     p1_try_p5
	ADDQ    $4, R15
	JMP     p1_line_start

p1_try_p5:
	CMPQ BX, $5
	JBE  p1_add_n
	MOVQ R8, AX
	MOVQ AX, DX
	SHRQ $5, DX
	MOVQ $0x0000070707070707, CX
	ANDQ CX, DX
	ORQ  DX, AX
	MOVQ $0x00001F1F1F1F1F1F, CX
	ANDQ CX, AX
	POPCNTQ AX, DX
	MOVQ    AX, CX
	SHRQ    $24, CX
	ORQ     AX, CX
	MOVQ    CX, R9
	SHRQ    $8, R9
	MOVQ    CX, R10
	SHRQ    $16, R10
	ORQ     R9, CX
	ORQ     R10, CX
	ANDQ    $0xFF, CX
	POPCNTQ CX, CX
	CMPQ    DX, CX
	JNE     p1_try_p6
	ADDQ    $5, R15
	JMP     p1_line_start

p1_try_p6:
	CMPQ BX, $6
	JBE  p1_add_n
	MOVQ R8, AX
	MOVQ AX, DX
	SHRQ $6, DX
	MOVQ $0x0000030303030303, CX
	ANDQ CX, DX
	ORQ  DX, AX
	MOVQ $0x00003F3F3F3F3F3F, CX
	ANDQ CX, AX
	POPCNTQ AX, DX
	MOVQ    AX, CX
	SHRQ    $24, CX
	ORQ     AX, CX
	MOVQ    CX, R9
	SHRQ    $8, R9
	MOVQ    CX, R10
	SHRQ    $16, R10
	ORQ     R9, CX
	ORQ     R10, CX
	ANDQ    $0xFF, CX
	POPCNTQ CX, CX
	CMPQ    DX, CX
	JNE     p1_try_p7
	ADDQ    $6, R15
	JMP     p1_line_start

p1_try_p7:
	CMPQ BX, $7
	JBE  p1_add_n
	MOVQ R8, AX
	MOVQ AX, DX
	SHRQ $7, DX
	MOVQ $0x0000010101010101, CX
	ANDQ CX, DX
	ORQ  DX, AX
	MOVQ $0x00007F7F7F7F7F7F, CX
	ANDQ CX, AX
	POPCNTQ AX, DX
	MOVQ    AX, CX
	SHRQ    $24, CX
	ORQ     AX, CX
	MOVQ    CX, R9
	SHRQ    $8, R9
	MOVQ    CX, R10
	SHRQ    $16, R10
	ORQ     R9, CX
	ORQ     R10, CX
	ANDQ    $0xFF, CX
	POPCNTQ CX, CX
	CMPQ    DX, CX
	JNE     p1_add_n
	ADDQ    $7, R15
	JMP     p1_line_start

p1_add_n:
	ADDQ BX, R15
	JMP  p1_line_start

// --- Medium-line path (9 <= len <= 64) ---
p1_spill_to_64:
	// Unpack 6 bytes of R8 into masks[0..5] on stack.
	MOVQ R8, AX
	MOVBLZX AX, DX; MOVQ DX, 0(SP);  SHRQ $8, AX
	MOVBLZX AX, DX; MOVQ DX, 8(SP);  SHRQ $8, AX
	MOVBLZX AX, DX; MOVQ DX, 16(SP); SHRQ $8, AX
	MOVBLZX AX, DX; MOVQ DX, 24(SP); SHRQ $8, AX
	MOVBLZX AX, DX; MOVQ DX, 32(SP); SHRQ $8, AX
	MOVBLZX AX, DX; MOVQ DX, 40(SP)
	MOVQ $0, 48(SP)
	MOVQ $0, 56(SP)

	// Current byte is still at (SI) with shift in CX and pos=8 in BX.
	MOVQ $256, DX // bit = 1 << 8

p1_64_loop:
	CMPQ BX, $64
	JAE  p1_fallback
	SHRQ $3, CX              // slot = shift >> 3 (0..5 for colors, 7 for '?')
	ORQ  DX, (SP)(CX*8)      // branchless store
	INCQ SI
	INCQ BX
	ADDQ DX, DX              // bit <<= 1

	CMPQ    SI, DI
	JAE     p1_64_end
	MOVBLZX (SI), AX
	MOVBLZX (R14)(AX*1), CX
	CMPQ    CX, $64
	JB      p1_64_loop

	CMPQ CX, $64
	JE   p1_64_nl
	CMPQ CX, $65
	JNE  p1_fallback
	INCQ SI
	CMPQ SI, DI
	JAE  p1_64_end
	CMPB (SI), $'\n'
	JNE  p1_64_end
	INCQ SI
	JMP  p1_64_end

p1_64_nl:
	INCQ SI

p1_64_end:
	// Compact active masks in-place into 0(SP)..40(SP).
	XORQ CX, CX
	XORQ DX, DX
p1_64_compact:
	MOVQ  (SP)(DX*8), AX
	TESTQ AX, AX
	JZ    p1_64_compact_next
	MOVQ  AX, (SP)(CX*8)
	INCQ  CX
p1_64_compact_next:
	INCQ DX
	CMPQ DX, $6
	JB   p1_64_compact

	CMPQ CX, $1
	JA   p1_64_search
	INCQ R15
	JMP  p1_line_start

p1_64_search:
	MOVQ BX, 72(SP) // n
	MOVQ CX, R8     // numColors
	MOVQ $2, R12    // p = 2

p1_64_p_loop:
	CMPQ R12, 72(SP)
	JAE  p1_64_found_n

	MOVQ $1, R9
	MOVQ R12, CX
	SHLQ CX, R9
	DECQ R9 // pMask = (1 << p) - 1

	XORQ R10, R10 // used = 0
	XORQ R11, R11 // c = 0

p1_64_color_loop:
	CMPQ R11, R8
	JAE  p1_64_found_p

	MOVQ (SP)(R11*8), AX
	MOVQ R12, CX
	MOVQ 72(SP), BX

p1_64_fold:
	MOVQ AX, DX
	SHRQ CX, DX
	ORQ  DX, AX
	ADDQ CX, CX
	CMPQ CX, BX
	JB   p1_64_fold

	ANDQ  R9, AX
	TESTQ R10, AX
	JNZ   p1_64_next_p
	ORQ   AX, R10
	INCQ  R11
	JMP   p1_64_color_loop

p1_64_next_p:
	INCQ R12
	JMP  p1_64_p_loop

p1_64_found_p:
	ADDQ R12, R15
	JMP  p1_line_start

p1_64_found_n:
	ADDQ 72(SP), R15
	JMP  p1_line_start

p1_fallback:
	MOVQ $-1, ret+24(FP)
	RET

p1_done:
	MOVQ R15, ret+24(FP)
	RET

// func stripWhitespaceAsm(src *byte, srcLen int, dst *byte) int
//
// Strips '\n', '\r', ' ', '\t' from src into dst and validates every remaining
// byte is in {'?', 'r', 'o', 'y', 'g', 'b', 'v'}. Returns written length or -1 on invalid byte.
TEXT ·stripWhitespaceAsm(SB), NOSPLIT, $0-32
	MOVQ src+0(FP), SI
	MOVQ srcLen+8(FP), CX
	MOVQ dst+16(FP), DI
	MOVQ DI, R8          // save dst start
	MOVQ $0x01224042, R9 // bitmask for 'b'(1),'g'(6),'o'(14),'r'(17),'v'(21),'y'(24) relative to 'a'

	TESTQ CX, CX
	JZ    sw_done

sw_loop:
	MOVBLZX (SI), AX
	INCQ    SI
	CMPB    AX, $'?'
	JE      sw_store
	CMPB    AX, $'\n'
	JE      sw_next

	LEAL -'a'(AX), DX
	CMPL DX, $26
	JAE  sw_check_ws
	BTQ  DX, R9
	JNC  sw_invalid

sw_store:
	MOVB AX, (DI)
	INCQ DI
	JMP  sw_next

sw_check_ws:
	CMPB AX, $'\r'
	JE   sw_next
	CMPB AX, $' '
	JE   sw_next
	CMPB AX, $'\t'
	JE   sw_next

sw_invalid:
	MOVQ $-1, ret+24(FP)
	RET

sw_next:
	DECQ CX
	JNZ  sw_loop

sw_done:
	SUBQ R8, DI
	MOVQ DI, ret+24(FP)
	RET

// func part2AVX2(flat *byte, n int, budget int64) int64
//
// L1-cache-resident AVX2 period finder with a strict work budget.
// For each candidate period p = 1..n-1:
//   Phase 1: 32-byte parallel AVX2 filter checking flat[i] vs flat[i+p].
//            Rejects ~97% of invalid periods in a single 32-byte YMM compare (~3 ns).
//   Phase 2: Exact residue-class verification across r = 0..min(p, n-p)-1.
// If budget reaches <= 0 (adversarial all-'?' input), returns -2 so caller falls back
// to exact O(n log n) NTT, guaranteeing O(n log n) worst-case complexity.
TEXT ·part2AVX2(SB), NOSPLIT, $0-32
	MOVQ flat+0(FP), R8   // base pointer
	MOVQ n+8(FP), R9      // n
	MOVQ budget+16(FP), R11

	// Broadcast '?' (0x3F) into Y0.
	MOVL         $0x3F3F3F3F, AX
	MOVD         AX, X0
	VPBROADCASTB X0, Y0

	// Preload flat[0..31] and flat[32..63] + their '?' masks into Y6..Y9 (n > 64 guaranteed).
	VMOVDQU  0(R8), Y6
	VPCMPEQB Y0, Y6, Y7
	VMOVDQU  32(R8), Y8
	VPCMPEQB Y0, Y8, Y9

	MOVQ $1, R10 // p = 1

p2_p_loop:
	CMPQ R10, R9
	JAE  p2_return_n

	// Phase 1: AVX2 32-byte conflict filter on flat[i] vs flat[i+p].
	MOVQ R9, R12
	SUBQ R10, R12 // limit = n - p
	CMPQ R12, $32
	JB   p2_phase2

	// Fast probe i = 0 using preloaded Y6 (flat[0..31]) and Y7 (flat[0..31] == '?').
	// Rejects ~97% of invalid periods in 6 AVX2 instructions without reloading flat[0..31].
	VMOVDQU   (R8)(R10*1), Y2
	VPCMPEQB  Y0, Y2, Y4
	VPCMPEQB  Y6, Y2, Y5
	VPOR      Y7, Y4, Y4
	VPOR      Y5, Y4, Y4
	VPMOVMSKB Y4, AX
	CMPL      AX, $-1
	JNE       p2_next_p

	SUBQ $32, R11
	JLE  p2_budget_exceeded

	CMPQ R12, $64
	JB   p2_phase2

	// Fast probe i = 32 using preloaded Y8 (flat[32..63]) and Y9 (flat[32..63] == '?').
	LEAQ      (R8)(R10*1), DI
	VMOVDQU   32(DI), Y2
	VPCMPEQB  Y0, Y2, Y4
	VPCMPEQB  Y8, Y2, Y5
	VPOR      Y9, Y4, Y4
	VPOR      Y5, Y4, Y4
	VPMOVMSKB Y4, AX
	CMPL      AX, $-1
	JNE       p2_next_p

	SUBQ $32, R11
	JLE  p2_budget_exceeded

	CMPQ R12, $96
	JB   p2_phase2

	LEAQ 64(R8), SI // ptrA = flat + 64
	ADDQ $64, DI    // ptrB = flat + p + 64
	MOVQ R12, CX
	SUBQ $32, CX    // last valid starting offset = limit - 32
	MOVQ $64, DX    // i = 64

p2_avx_loop:
	VMOVDQU   (SI), Y1
	VMOVDQU   (DI), Y2
	VPCMPEQB  Y0, Y1, Y3 // a == '?'
	VPCMPEQB  Y0, Y2, Y4 // b == '?'
	VPCMPEQB  Y1, Y2, Y5 // a == b
	VPOR      Y3, Y4, Y3
	VPOR      Y3, Y5, Y3 // ok = (a=='?') | (b=='?') | (a==b)
	VPMOVMSKB Y3, AX
	CMPL      AX, $-1
	JNE       p2_next_p  // conflict found!

	SUBQ $32, R11
	JLE  p2_budget_exceeded

	ADDQ $32, DX
	CMPQ DX, CX
	JA   p2_phase2
	ADDQ $32, SI
	ADDQ $32, DI
	JMP  p2_avx_loop

p2_phase2:
	// Exact verification of all residue classes r in [0, min(p, n-p)).
	// R12 currently holds n - p.
	MOVQ    R10, R13
	CMPQ    R12, R13
	CMOVQLT R12, R13 // rLimit = min(p, n - p)

	XORQ BX, BX // r = 0

p2_r_loop:
	CMPQ BX, R13
	JAE  p2_return_p

	XORL CX, CX // color = 0
	MOVQ BX, DX // idx = r

p2_idx_loop:
	CMPQ    DX, R9
	JAE     p2_next_r
	MOVBLZX (R8)(DX*1), AX
	CMPB    AX, $'?'
	JE      p2_idx_next
	TESTL   CX, CX
	JZ      p2_set_color
	CMPL    AX, CX
	JNE     p2_next_p
	JMP     p2_idx_next

p2_set_color:
	MOVL AX, CX

p2_idx_next:
	ADDQ R10, DX
	JMP  p2_idx_loop

p2_next_r:
	// Charge budget once per residue class (at least 2 elements visited per r < n-p).
	SUBQ $2, R11
	JLE  p2_budget_exceeded
	INCQ BX
	JMP  p2_r_loop

p2_next_p:
	INCQ R10
	JMP  p2_p_loop

p2_return_p:
	VZEROUPPER
	MOVQ R10, ret+24(FP)
	RET

p2_return_n:
	VZEROUPPER
	MOVQ R9, ret+24(FP)
	RET

p2_budget_exceeded:
	VZEROUPPER
	MOVQ $-2, ret+24(FP)
	RET
