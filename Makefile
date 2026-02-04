.PHONY: all deps build test clean

RANDOMX_DIR = deps/RandomX
RANDOMX_BUILD = $(RANDOMX_DIR)/build

all: deps build

# Clone and build RandomX C++ library
deps:
	@if [ ! -d "$(RANDOMX_DIR)" ]; then \
		echo "Cloning RandomX..."; \
		mkdir -p deps; \
		git clone --depth 1 https://github.com/tevador/RandomX.git $(RANDOMX_DIR); \
	fi
	@if [ ! -f "$(RANDOMX_BUILD)/librandomx.a" ]; then \
		echo "Building RandomX..."; \
		mkdir -p $(RANDOMX_BUILD); \
		cd $(RANDOMX_BUILD) && cmake .. && make -j$$(nproc); \
	fi
	@echo "RandomX library ready at $(RANDOMX_BUILD)/librandomx.a"

# Build the Go package
build: deps
	go build -v ./...

# Run tests
test: deps
	go test -v ./...

# Clean everything
clean:
	rm -rf deps
	go clean

# Install RandomX system-wide (requires sudo)
install-system: deps
	sudo cp $(RANDOMX_BUILD)/librandomx.a /usr/local/lib/
	sudo cp $(RANDOMX_DIR)/src/randomx.h /usr/local/include/
	sudo ldconfig
