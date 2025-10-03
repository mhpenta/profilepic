package profilepic

import (
	"crypto/md5" // #nosec G501 - MD5 used for identicon generation, not cryptography
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
)

var colorPalette = []color.RGBA{
	{92, 107, 192, 255},
	{142, 68, 173, 255},
	{239, 83, 80, 255},
	{255, 138, 101, 255},
	{255, 193, 7, 255},
	{76, 175, 80, 255},
	{0, 150, 136, 255},
	{3, 169, 244, 255},
	{156, 39, 176, 255},
	{233, 30, 99, 255},
	{255, 152, 0, 255},
	{139, 195, 74, 255},
	{0, 188, 212, 255},
	{103, 58, 183, 255},
	{244, 67, 54, 255},
	{205, 220, 57, 255},
	{255, 87, 34, 255},
	{96, 125, 139, 255},
	{121, 85, 72, 255},
	{63, 81, 181, 255},
}

// Generator creates anonymous profile pictures similar to GitHub identicons.
type Generator struct {
	Size      int
	GridSize  int
	blockSize int
}

// NewGenerator creates a new profile picture generator with default settings.
func NewGenerator() *Generator {
	return &Generator{
		Size:     460,
		GridSize: 5,
	}
}

// WithSize sets the output image size in pixels.
func (g *Generator) WithSize(size int) *Generator {
	g.Size = size
	return g
}

// WithGridSize sets the grid size.
func (g *Generator) WithGridSize(gridSize int) *Generator {
	g.GridSize = gridSize
	return g
}

// Generate creates a profile picture based on the input string.
func (g *Generator) Generate(input string) *image.RGBA {
	g.blockSize = g.Size / g.GridSize

	var bestImg *image.RGBA
	bestScore := 0.0

	for attempt := 0; attempt < 5; attempt++ {
		hashInput := input
		if attempt > 0 {
			hashInput = input + string(rune(attempt))
		}

		hash := md5.Sum([]byte(hashInput))
		colorIdx := int(hash[0]) % len(colorPalette)
		bgColor := colorPalette[colorIdx]
		pattern := g.generatePattern(hash)
		score := g.scorePattern(pattern)

		if score > bestScore {
			bestScore = score
			bestImg = g.renderPattern(pattern, bgColor)
		}
	}

	return bestImg
}

func (g *Generator) generatePattern(hash [16]byte) [][]bool {
	pattern := make([][]bool, g.GridSize)
	for i := range pattern {
		pattern[i] = make([]bool, g.GridSize)
	}

	for row := 0; row < g.GridSize; row++ {
		for col := 0; col < (g.GridSize+1)/2; col++ {
			byteIndex := (row*(g.GridSize+1)/2 + col) % len(hash)
			filled := hash[byteIndex]%2 == 0
			pattern[row][col] = filled

			if col < g.GridSize/2 {
				pattern[row][g.GridSize-1-col] = filled
			}
		}
	}

	return pattern
}

func (g *Generator) scorePattern(pattern [][]bool) float64 {
	totalCells := g.GridSize * g.GridSize
	filledCount := 0

	for row := 0; row < g.GridSize; row++ {
		for col := 0; col < g.GridSize; col++ {
			if pattern[row][col] {
				filledCount++
			}
		}
	}

	density := float64(filledCount) / float64(totalCells)

	var score float64
	if density < 0.4 {
		score = density * 2.5
	} else if density > 0.7 {
		score = (1.0 - density) * 3.3
	} else {
		score = 1.0
	}

	rowsWithContent := 0
	for row := 0; row < g.GridSize; row++ {
		for col := 0; col < g.GridSize; col++ {
			if pattern[row][col] {
				rowsWithContent++
				break
			}
		}
	}

	if rowsWithContent >= g.GridSize-1 {
		score += 0.3
	}

	return score
}

func (g *Generator) renderPattern(pattern [][]bool, bgColor color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, g.Size, g.Size))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	for row := 0; row < g.GridSize; row++ {
		for col := 0; col < g.GridSize; col++ {
			if pattern[row][col] {
				g.fillBlock(img, row, col, bgColor)
			}
		}
	}

	return img
}

func (g *Generator) fillBlock(img *image.RGBA, row, col int, c color.Color) {
	startX := col * g.blockSize
	startY := row * g.blockSize

	for y := startY; y < startY+g.blockSize && y < g.Size; y++ {
		for x := startX; x < startX+g.blockSize && x < g.Size; x++ {
			img.Set(x, y, c)
		}
	}
}

// GenerateAndWrite generates a profile picture and writes it to the provided writer.
func (g *Generator) GenerateAndWrite(input string, w io.Writer) error {
	img := g.Generate(input)
	return png.Encode(w, img)
}
