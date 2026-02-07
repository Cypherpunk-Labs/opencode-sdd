#!/bin/bash
#
# opencode-workflows Installation Script
# Installs workflow commands and skills to opencode config directory
#

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default config directory
OPENCODE_CONFIG_DIR="${OPENCODE_CONFIG_DIR:-$HOME/.config/opencode}"

# Script directory (where this script is located)
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

echo -e "${GREEN}╔════════════════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║   Opencode Workflow Templates Installation          ║${NC}"
echo -e "${Green}╚════════════════════════════════════════════════════╝${NC}"
echo ""

# Parse arguments
VERBOSE=false
FORCE=false
while [[ $# -gt 0 ]]; do
    case $1 in
        --verbose)
            VERBOSE=true
            shift
            ;;
        --force)
            FORCE=true
            shift
            ;;
        *)
            echo "Unknown option: $1"
            echo "Usage: $0 [--verbose] [--force]"
            exit 1
            ;;
    esac
done

# Function to copy with verbose output
copy_with_status() {
    local src="$1"
    local dst="$2"
    local description="$3"

    if [ "$VERBOSE" = true ]; then
        echo "  Copying: $src -> $dst"
    fi

    if [ -f "$src" ]; then
        mkdir -p "$dst"
        cp "$src" "$dst"
    elif [ -d "$src" ]; then
        cp -r "$src" "$dst"
    fi

    echo -e "  ${GREEN}✓${NC} $description"
}

echo "Installing to: $OPENCODE_CONFIG_DIR"
echo ""

# Create directories
echo "Creating directories..."
mkdir -p "$OPENCODE_CONFIG_DIR/commands"
mkdir -p "$OPENCODE_CONFIG_DIR/skills"
echo "  ✓ Directories created"
echo ""

# Install commands
echo "Installing commands..."
COMMANDS_DIR="$SCRIPT_DIR/commands"
if [ -d "$COMMANDS_DIR" ]; then
    for cmd in "$COMMANDS_DIR"/*.md; do
        if [ -f "$cmd" ]; then
            cmd_name=$(basename "$cmd" .md)
            copy_with_status "$cmd" "$OPENCODE_CONFIG_DIR/commands/" "Command: /$cmd_name"
        fi
    done
else
    echo -e "  ${YELLOW}⚠${NC} Commands directory not found: $COMMANDS_DIR"
fi
echo ""

# Install skills
echo "Installing skills..."
SKILLS_DIR="$SCRIPT_DIR/skills"
if [ -d "$SKILLS_DIR" ]; then
    for skill in "$SKILLS_DIR"/*; do
        if [ -d "$skill" ]; then
            skill_name=$(basename "$skill")
            SKILL_FILE="$skill/SKILL.md"
            if [ -f "$SKILL_FILE" ]; then
                copy_with_status "$SKILL_FILE" "$OPENCODE_CONFIG_DIR/skills/$skill_name/" "Skill: $skill_name"
            fi
        fi
    done
else
    echo -e "  ${YELLOW}⚠${NC} Skills directory not found: $SKILLS_DIR"
fi
echo ""

# Summary
echo -e "${GREEN}╔════════════════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║   Installation Complete!                          ║${NC}"
echo -e "${GREEN}╚════════════════════════════════════════════════════╝${NC}"
echo ""
echo "Available commands:"
echo "  /workflow  - Show available workflows"
echo "  /agile     - Start agile workflow"
echo "  /refactor  - Start refactoring workflow"
echo "  /continue  - Continue current workflow stage"
echo ""
echo "Generated artifacts will be saved in your workspace folder."
echo ""
echo "To get started, run:"
echo "  cd /path/to/your/project"
echo "  opencode"
echo "  /agile \"describe your feature\""
echo ""
