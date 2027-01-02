CC      := gcc
CFLAGS  := -O3 -march=native -pthread -std=c11 -Wall -Wextra -Wpedantic
LDFLAGS := -pthread

SRCS    := main.c bigint.c lattice.c
OBJS    := $(SRCS:.c=.o)
TARGET  := twin_finder

all: $(TARGET)

$(TARGET): $(OBJS)
	$(CC) $(CFLAGS) -o $@ $(OBJS) $(LDFLAGS)

%.o: %.c bigint.h lattice.h
	$(CC) $(CFLAGS) -c $< -o $@

clean:
	rm -f $(OBJS) $(TARGET)

.PHONY: all clean
