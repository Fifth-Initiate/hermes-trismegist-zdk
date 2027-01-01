CC ?= cc
CFLAGS ?= -std=c11 -O2 -Wall -Wextra -Werror
punchvm: punchvm.c program_builtin.h setup_builtin.h
	$(CC) $(CFLAGS) -o $@ punchvm.c -lm
