package aseprite

import (
	"fmt"
	"strings"
	"testing"
)

// stubMapper prefixes paths so tests can observe translation without wslpath.
type stubMapper struct{}

func (stubMapper) ToAseprite(p string) (string, error) {
	return `Z:\mapped` + strings.ReplaceAll(p, "/", `\`), nil
}

// failMapper always errors, for surfacing translation failures.
type failMapper struct{}

func (failMapper) ToAseprite(p string) (string, error) {
	return "", fmt.Errorf("boom: %s", p)
}

func TestCreateCanvasMapsSavePathButPrintsOriginal(t *testing.T) {
	g := NewLuaGeneratorWithMapper(stubMapper{})
	script := g.CreateCanvas(8, 8, ColorModeRGB, "/tmp/pixel-mcp/s.aseprite")
	if !strings.Contains(script, `spr:saveAs("Z:\\mapped\\tmp\\pixel-mcp\\s.aseprite")`) {
		t.Errorf("saveAs should use mapped+escaped path, got:\n%s", script)
	}
	if !strings.Contains(script, `print("/tmp/pixel-mcp/s.aseprite")`) {
		t.Errorf("print should echo original host path, got:\n%s", script)
	}
}

func TestDefaultGeneratorLeavesPathsUnchanged(t *testing.T) {
	g := NewLuaGenerator()
	script := g.CreateCanvas(8, 8, ColorModeRGB, "/tmp/pixel-mcp/s.aseprite")
	if !strings.Contains(script, `spr:saveAs("/tmp/pixel-mcp/s.aseprite")`) {
		t.Errorf("identity generator must not alter paths, got:\n%s", script)
	}
}

func TestGeneratorsMapEmbeddedPaths(t *testing.T) {
	g := NewLuaGeneratorWithMapper(stubMapper{})
	x, y := 1, 2
	tests := []struct {
		name   string
		script string
	}{
		{"ExportSprite", g.ExportSprite("/tmp/out.png", 0)},
		{"ExportSpritesheet", g.ExportSpritesheet("/tmp/sheet.png", "horizontal", 0, false)},
		{"ImportImage", g.ImportImage("/tmp/in.png", "Layer 1", 1, &x, &y)},
		{"SaveAs", g.SaveAs("/tmp/new.aseprite")},
		{"ReplaceWithImage", g.ReplaceWithImage("/tmp/dith.png")},
		{"ApplyAutoShadingResult", g.ApplyAutoShadingResult("/tmp/shade.png", "Layer 1", 1, nil, 0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(tt.script, `Z:\\mapped\\tmp`) {
				t.Errorf("script does not contain mapped, Lua-escaped path:\n%s", tt.script)
			}
		})
	}
}

func TestGeneratorSurfacesMappingErrors(t *testing.T) {
	g := NewLuaGeneratorWithMapper(failMapper{})
	script := g.SaveAs("/tmp/new.aseprite")
	if !strings.Contains(script, `error("`) || !strings.Contains(script, "path translation failed") {
		t.Errorf("expected error() script on mapping failure, got:\n%s", script)
	}
}
