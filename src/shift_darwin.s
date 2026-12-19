//go:build darwin && (amd64 || arm64)

#include "textflag.h"

TEXT cgEventSourceFlagsStateTrampoline<>(SB),NOSPLIT,$0-0
	JMP	libc_CGEventSourceFlagsState(SB)
GLOBL	·cgEventSourceFlagsStateTrampolineAddr(SB), RODATA, $8
DATA	·cgEventSourceFlagsStateTrampolineAddr(SB)/8, $cgEventSourceFlagsStateTrampoline<>(SB)
