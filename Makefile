BINDIR := $(HOME)/go/bin

.PHONY: all build install clean eth-client-versions install-eth-client-versions

# Build and install all tools
all: install

# Build all tools locally
build: eth-client-versions

# Install all tools to $(BINDIR)
install: install-eth-client-versions

# eth-client-versions
eth-client-versions:
	go -C eth-client-versions build -o eth-client-versions .

install-eth-client-versions: eth-client-versions
	mkdir -p $(BINDIR)
	cp eth-client-versions/eth-client-versions $(BINDIR)/helper-eth-client-versions

# Clean all build artifacts
clean:
	rm -f eth-client-versions/eth-client-versions
	rm -f $(BINDIR)/helper-eth-client-versions
