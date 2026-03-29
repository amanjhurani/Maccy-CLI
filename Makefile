BINARY = clipd
INSTALL_DIR = /usr/local/bin

.PHONY: all build install uninstall clean deps

all: build

deps:
	go mod tidy

build: deps
	go build -o $(BINARY) ./cmd/clipd

install: build
	@echo "Installing $(BINARY) to $(INSTALL_DIR)..."
	cp $(BINARY) $(INSTALL_DIR)/$(BINARY)
	chmod +x $(INSTALL_DIR)/$(BINARY)
	@echo "Done. Run: clipd"

uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY)

clean:
	rm -f $(BINARY)
