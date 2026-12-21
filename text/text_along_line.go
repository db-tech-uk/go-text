package text

import (
	"fmt"
	"math"

	"github.com/llgcode/draw2d/draw2dimg"

	"github.com/db-tech-uk/go-text/fonts"
)

type TextGlyph struct {
	Char     rune
	Pos      []float64
	Rotation float64
}

// TextAlongLine lays label out along a line (see GetLetterPositions): a glyph
// for each letter, at its position and rotation.
func TextAlongLine(gc *draw2dimg.GraphicContext, label string, lineCoords [][]float64, tf fonts.TypeFace) ([]TextGlyph, error) {
	charpositions, err := GetLetterPositions(label, lineCoords, tf)
	if err != nil {
		return []TextGlyph{}, err
	}

	textGlyphs := make([]TextGlyph, 0, len(charpositions))

	// by letter, not by byte: a name may have letters outside ASCII (ŵ, é)
	for i, c := range []rune(label) {
		p := charpositions[i]
		textGlyphs = append(textGlyphs, TextGlyph{Char: c, Pos: []float64{p.X, p.Y}, Rotation: p.Angle})
	}

	return textGlyphs, nil
}

// GetLetterPositions places the letters of label along a line. Each letter
// starts its advance width (plus the typeface's spacing) after the one before,
// measured along the line, and is turned to follow the line across its own
// width. Its position is its baseline start, lifted a third of the font's
// height so the letters sit centred on the line; Angle is in degrees.
//
// A letter is placed if at least half of it is on the line. If not every
// letter is, the letters that are and an error are returned.
//
// Letters were once laid out segment by segment, and a segment shorter than
// half a letter got none and its length was lost, so on a bending line with
// close vertices (a road on a zoomed out map) the letters came out with gaps,
// or not at all.
func GetLetterPositions(label string, lineCoords [][]float64, tf fonts.TypeFace) ([]LetterPosition, error) {
	charMetrics := getCharMetrics(label, tf)
	fm := fonts.GetFaceMetrics(tf)
	lift := fm.Height / 3
	length := lineLength(lineCoords)

	letterPositions := make([]LetterPosition, 0, len(charMetrics))
	along := 0.0

	for _, cm := range charMetrics {
		if along+cm.Width/2 > length {
			break
		}

		x, y := pointAlong(lineCoords, along)
		angle := directionAlong(lineCoords, along, math.Max(cm.Width, 1), length)
		radians := angle * math.Pi / 180

		letterPositions = append(letterPositions, LetterPosition{
			Char:  cm.Char,
			X:     x - math.Sin(radians)*lift,
			Y:     y + math.Cos(radians)*lift,
			Angle: angle,
		})

		along += cm.Width
	}

	if len(letterPositions) < len(charMetrics) {
		return letterPositions,
			fmt.Errorf("[%v] the letters dont fit on the line [%v:%v] (%v:%v)", label, len(letterPositions), len(charMetrics), fm.Height, tf.Spacing)
	}

	return letterPositions, nil
}

// lineLength is the length of a line.
func lineLength(lineCoords [][]float64) float64 {
	var length float64
	for i := 1; i < len(lineCoords); i++ {
		length += math.Hypot(lineCoords[i][0]-lineCoords[i-1][0], lineCoords[i][1]-lineCoords[i-1][1])
	}

	return length
}

// pointAlong is the point distance along a line, or its end.
func pointAlong(lineCoords [][]float64, distance float64) (float64, float64) {
	for i := 1; i < len(lineCoords); i++ {
		a, b := lineCoords[i-1], lineCoords[i]
		segment := math.Hypot(b[0]-a[0], b[1]-a[1])

		if distance <= segment {
			t := 0.0
			if segment > 0 {
				t = distance / segment
			}

			return a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1])
		}
		distance -= segment
	}

	last := lineCoords[len(lineCoords)-1]

	return last[0], last[1]
}

// directionAlong is the direction, in degrees, of the line across width from
// distance along it: the chord from there to width further on, kept on the
// line (and at least a unit long) near its end.
func directionAlong(lineCoords [][]float64, distance, width, length float64) float64 {
	end := math.Min(distance+width, length)
	start := math.Max(math.Min(distance, end-1), 0)

	x0, y0 := pointAlong(lineCoords, start)
	x1, y1 := pointAlong(lineCoords, end)

	return math.Atan2(y1-y0, x1-x0) * 180 / math.Pi
}

func getCharMetrics(label string, tf fonts.TypeFace) []CharMetric {
	charMetrics := make([]CharMetric, 0, len(label))

	for _, r := range label {
		charMetrics = append(charMetrics, CharMetric{
			Char:    string(r),
			Metrics: fonts.GetGlyphMetrics(tf, r),
			Width:   fonts.GetGlyphWidth(tf, r) + tf.Spacing,
		})
	}

	return charMetrics
}

// calculate the angle and distance travelled from the origin to each point along the line
// also record the coordintaes of each point from the origin.
func GetLineData(lineCoords [][]float64) MultiLineData {
	var lineData MultiLineData
	var prevPos []float64
	var x, y float64

	for key, pos := range lineCoords {
		if key > 0 {
			x = pos[0] - prevPos[0]
			y = pos[1] - prevPos[1]

			angle := math.Atan2(y, x) / (math.Pi / 180)
			hypotenuse := math.Sqrt(x*x + y*y)

			lineData = append(lineData, LineData{
				Pos: []float64{
					x,
					y,
				},
				Angle:  angle,
				Length: hypotenuse,
			})
		}

		prevPos = []float64{
			pos[0],
			pos[1],
		}
	}

	return lineData
}
