package tui

import "testing"

func TestTransportStyle_UsesExpectedBrandColor(t *testing.T) {
	tests := []struct {
		name      string
		transport string
		wantBg    any
	}{
		{name: "ubahn", transport: "UBAHN", wantBg: ColorUBahn},
		{name: "sbahn", transport: "SBAHN", wantBg: ColorSBahn},
		{name: "tram", transport: "TRAM", wantBg: ColorTram},
		{name: "bus", transport: "BUS", wantBg: ColorBus},
		{name: "regional bus", transport: "REGIONAL_BUS", wantBg: ColorBus},
		{name: "bahn", transport: "BAHN", wantBg: ColorBahn},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := TransportStyle(tt.transport)
			if got := style.GetBackground(); got != tt.wantBg {
				t.Fatalf("expected background %v, got %v", tt.wantBg, got)
			}
			if !style.GetBold() {
				t.Fatal("expected transport label style to be bold")
			}
			if style.GetPaddingLeft() != 1 || style.GetPaddingRight() != 1 {
				t.Fatalf("expected horizontal padding 1, got left=%d right=%d", style.GetPaddingLeft(), style.GetPaddingRight())
			}
		})
	}
}

func TestTransportStyle_FallbackKeepsPaddingWithoutTransportColor(t *testing.T) {
	style := TransportStyle("UNKNOWN")
	if style.GetBold() {
		t.Fatal("expected unknown transport type to use the plain fallback style")
	}
	if style.GetPaddingLeft() != 1 || style.GetPaddingRight() != 1 {
		t.Fatalf("expected horizontal padding 1, got left=%d right=%d", style.GetPaddingLeft(), style.GetPaddingRight())
	}
}

func TestCancelledStyle_StrikesThroughContent(t *testing.T) {
	if !StyleCancelled.GetStrikethrough() {
		t.Fatal("expected cancelled style to use strikethrough")
	}
}
