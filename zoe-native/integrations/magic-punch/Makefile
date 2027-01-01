CC ?= cc
CFLAGS ?= -std=c11 -O2 -Wall -Wextra -Werror
LDFLAGS ?= -static
punchvm: punchvm.c program_builtin.h setup_builtin.h
	$(CC) $(CFLAGS) $(LDFLAGS) -o $@ punchvm.c -lm
