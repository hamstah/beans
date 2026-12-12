# Build all three executables, including the web UI.
build:
    mise run build

# Prepare dependencies and generated code.
setup:
    mise run setup

# Build and install in BINDIR (default: ~/.local/bin).
install:
    mise run install

# Regenerate Go and TypeScript GraphQL code.
codegen:
    mise run codegen

# Start the development servers.
dev:
    mise run dev

# Run browser and Go tests.
test:
    mise run test
