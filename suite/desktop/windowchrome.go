package desktop

import (
	"fmt"
	"strconv"
	"strings"
)

func rgbHex(rgb string) string {
	inner, ok := strings.CutPrefix(strings.TrimSpace(rgb), "rgb(")
	if !ok {
		return ""
	}
	inner, ok = strings.CutSuffix(inner, ")")
	if !ok {
		return ""
	}
	parts := strings.Split(inner, ",")
	if len(parts) != 3 {
		return ""
	}
	var out [3]int
	for i, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 0 || n > 255 {
			return ""
		}
		out[i] = n
	}
	return fmt.Sprintf("#%02x%02x%02x", out[0], out[1], out[2])
}

func fitWorkArea(width, height, areaWidth, areaHeight, dpi int) (int, int) {
	if dpi <= 0 || areaWidth <= 0 || areaHeight <= 0 {
		return width, height
	}
	return min(width, areaWidth*96/dpi), min(height, areaHeight*96/dpi)
}
