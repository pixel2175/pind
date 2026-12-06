BINARY := pind
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null)
CONFIG := $(HOME)/.config/pind/main.lua
EXAMPLE := example.lua
PREFIX := $(if $(filter 0,$(shell id -u)),/usr/bin,$(HOME)/.local/bin)
TARGET := $(PREFIX)/$(BINARY)

VERSION := 0.2.0
LDFLAGS := -X 'pind/src/parser.VERSION=$(VERSION)$(if $(COMMIT), (git: $(COMMIT)))'

.PHONY: all init build install uninstall clean

all: build

init:
	@mkdir -p $(dir $(CONFIG))
	@cp $(EXAMPLE) $(CONFIG)
	@printf "\033[1;32m==>\033[0m Created \033[1m$(CONFIG)\033[0m\n"

build:
	@printf "\033[1;34m==>\033[0m Compiling $(BINARY)...\n"
	@go build -ldflags="$(LDFLAGS)" -o $(BINARY) ./src
	@printf "\033[1;32m==>\033[0m Built \033[1m./$(BINARY)\033[0m\n"

install: build init
	@printf "\033[1;34m==>\033[0m Installing $(BINARY) to \033[1m$(PREFIX)\033[0m...\n"
	@mkdir -p $(PREFIX)
	@install -m 755 $(BINARY) $(TARGET)
	@printf "\033[1;32m==>\033[0m Installed \033[1m$(TARGET)\033[0m\n"

uninstall:
	@printf "\033[1;34m==>\033[0m Removing $(TARGET)...\n"
	@rm -f $(TARGET)
	@printf "\033[1;32m==>\033[0m Uninstalled $(BINARY)\n"

clean:
	@printf "\033[1;34m==>\033[0m Removing local binary...\n"
	@rm -f $(BINARY)
	@printf "\033[1;32m==>\033[0m Clean\n"
