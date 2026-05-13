#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALL_SCRIPT_VERSION=$(grep '^var Version = ' "$SCRIPT_DIR/cmd/root.go" | sed 's/.*"\(.*\)".*/\1/')

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

info() {
    echo -e "${BLUE}ℹ${NC} $1"
}

success() {
    echo -e "${GREEN}✓${NC} $1"
}

warn() {
    echo -e "${YELLOW}⚠${NC} $1"
}

error() {
    echo -e "${RED}✗${NC} $1"
}

detect_shell() {
    if [ -n "$SHELL" ]; then
        case "$SHELL" in
            */zsh)  echo "zsh" ;;
            */bash) echo "bash" ;;
            */fish) echo "fish" ;;
            *)      echo "" ;;
        esac
    fi
}

get_completion_dir() {
    local shell="$1"
    local home_dir="$HOME"
    
    case "$shell" in
        zsh)
            echo "$home_dir/.zfunc"
            ;;
        bash)
            if [ "$(uname)" = "Darwin" ]; then
                local brew_prefix
                brew_prefix=$(brew --prefix 2>/dev/null || echo "/usr/local")
                echo "$brew_prefix/etc/bash_completion.d"
            else
                echo "/etc/bash_completion.d"
            fi
            ;;
        fish)
            echo "$home_dir/.config/fish/completions"
            ;;
    esac
}

install_completion() {
    local shell="$1"
    local completion_dir
    completion_dir=$(get_completion_dir "$shell")
    
    if [ -z "$completion_dir" ]; then
        warn "Could not determine completion directory for $shell"
        return 1
    fi
    
    mkdir -p "$completion_dir"
    
    local completion_file
    case "$shell" in
        zsh)  completion_file="$completion_dir/_skill-sync" ;;
        bash) completion_file="$completion_dir/skill-sync" ;;
        fish) completion_file="$completion_dir/skill-sync.fish" ;;
    esac
    
    if skill-sync completion "$shell" > "$completion_file" 2>/dev/null; then
        success "Installed $shell completion: $completion_file"
        return 0
    else
        warn "Failed to install $shell completion"
        return 1
    fi
}

main() {
    echo
    echo "  ███████╗██╗ ██╗██╗██╗ ██╗ ███████╗"
    echo "  ██╔════╝██║ ██╔╝██║██║ ██║ ██╔════╝"
    echo "  ███████╗█████╔╝ ██║██║ ██║ ███████╗"
    echo "  ╚════██║██╔═██╗ ██║██║ ██║ ╚════██║"
    echo "  ███████║██║ ██╗██║███████╗███████╗███████║"
    echo "  ╚══════╝╚═╝ ╚═╝╚═╝╚══════╝╚══════╝╚══════╝"
    echo
    echo -e "  ${BLUE}Installer v${INSTALL_SCRIPT_VERSION}${NC}"
    echo
    
    cd "$SCRIPT_DIR"
    
    info "Installing skill-sync..."
    
    if ! command -v go &> /dev/null; then
        error "Go is not installed. Please install Go first: https://golang.org/doc/install"
        exit 1
    fi
    
    if go install .; then
        success "skill-sync installed successfully"
    else
        error "Failed to install skill-sync"
        exit 1
    fi
    
    if ! command -v skill-sync &> /dev/null; then
        warn "skill-sync is not in PATH. You may need to add GOPATH/bin to your PATH"
        info "GOPATH: $(go env GOPATH)"
        info "GOBIN: $(go env GOBIN)"
        COMPLETION_INSTALL=false
    else
        COMPLETION_INSTALL=true
    fi
    
    if [ "$COMPLETION_INSTALL" = true ]; then
        echo
        info "Installing shell completion..."
        
        SHELL_TYPE=$(detect_shell)
        
        if [ -n "$SHELL_TYPE" ]; then
            info "Detected shell: $SHELL_TYPE"
            if install_completion "$SHELL_TYPE"; then
                COMPLETION_INSTALLED=true
            else
                COMPLETION_INSTALLED=false
            fi
        else
            warn "Could not detect shell type. Skipping completion installation"
            info "You can manually install completion later with: skill-sync completion install"
            COMPLETION_INSTALLED=false
        fi
    fi
    
    echo
    success "Installation complete!"
    echo
    
    if [ "$COMPLETION_INSTALL" = true ] && [ "$COMPLETION_INSTALLED" = true ]; then
        SHELL_TYPE=${SHELL_TYPE:-$(detect_shell)}
        case "$SHELL_TYPE" in
            zsh)  info "To activate completion, run: source ~/.zshrc" ;;
            bash) info "To activate completion, run: source ~/.bashrc" ;;
            fish) info "To activate completion, run: source ~/.config/fish/config.fish" ;;
        esac
    elif [ "$COMPLETION_INSTALL" = true ]; then
        info "To install completion manually, run: skill-sync completion install"
    fi
    
    echo
}

main "$@"
