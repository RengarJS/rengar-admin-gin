package captcha

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/big"
)

const (
	SliderWidth  = 320
	SliderHeight = 160
	PuzzleSize   = 56
	SliderMinX   = 80
	SliderMaxX   = SliderWidth - PuzzleSize - 16 // 248
	SliderMinY   = 16
	SliderMaxY   = SliderHeight - PuzzleSize - 16 // 88
	DecoyCount   = 2
)

// SliderPuzzleResult 滑块拼图验证码图片与目标坐标
type SliderPuzzleResult struct {
	BackgroundImage string
	PuzzleImage     string
	Width           int
	Height          int
	PuzzleSize      int
	X               int
	Y               int
}

type rgb struct {
	r, g, b uint8
}

type themePalette struct {
	topLeft, topRight, bottomLeft, bottomRight rgb
	accent1, accent2, accent3                  rgb
	mountain1, mountain2, mountain3            rgb
}

type jigsawTabs struct {
	top, right, bottom, left int
}

var themes = []themePalette{
	// 0: Aurora Indigo & Teal
	{
		topLeft: rgb{22, 38, 86}, topRight: rgb{62, 46, 132},
		bottomLeft: rgb{19, 118, 146}, bottomRight: rgb{94, 64, 162},
		accent1: rgb{72, 229, 204}, accent2: rgb{164, 118, 255}, accent3: rgb{255, 186, 120},
		mountain1: rgb{26, 64, 108}, mountain2: rgb{18, 46, 84}, mountain3: rgb{13, 32, 62},
	},
	// 1: Sunset Coral & Amber
	{
		topLeft: rgb{58, 38, 96}, topRight: rgb{184, 76, 108},
		bottomLeft: rgb{244, 146, 96}, bottomRight: rgb{250, 196, 114},
		accent1: rgb{255, 230, 158}, accent2: rgb{255, 128, 148}, accent3: rgb{142, 98, 204},
		mountain1: rgb{132, 62, 98}, mountain2: rgb{88, 42, 84}, mountain3: rgb{52, 28, 66},
	},
	// 2: Emerald Forest & Mint
	{
		topLeft: rgb{16, 82, 92}, topRight: rgb{34, 148, 132},
		bottomLeft: rgb{72, 192, 152}, bottomRight: rgb{154, 222, 168},
		accent1: rgb{212, 250, 188}, accent2: rgb{66, 216, 206}, accent3: rgb{248, 212, 124},
		mountain1: rgb{24, 112, 104}, mountain2: rgb{16, 84, 82}, mountain3: rgb{11, 58, 62},
	},
	// 3: Ocean Sky & Cobalt
	{
		topLeft: rgb{26, 104, 196}, topRight: rgb{58, 172, 228},
		bottomLeft: rgb{126, 214, 242}, bottomRight: rgb{64, 132, 218},
		accent1: rgb{255, 246, 206}, accent2: rgb{116, 236, 255}, accent3: rgb{255, 174, 142},
		mountain1: rgb{34, 98, 162}, mountain2: rgb{24, 72, 132}, mountain3: rgb{16, 50, 98},
	},
	// 4: Prism Violet & Rose
	{
		topLeft: rgb{74, 44, 146}, topRight: rgb{194, 72, 146},
		bottomLeft: rgb{58, 128, 214}, bottomRight: rgb{244, 156, 126},
		accent1: rgb{255, 214, 156}, accent2: rgb{134, 224, 255}, accent3: rgb{255, 132, 192},
		mountain1: rgb{84, 52, 128}, mountain2: rgb{56, 38, 102}, mountain3: rgb{36, 26, 74},
	},
}

func randBelow(n int) int {
	if n <= 1 {
		return 0
	}
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(v.Int64())
}

func randInt(low, highInclusive int) int {
	if highInclusive <= low {
		return low
	}
	return low + randBelow(highInclusive-low+1)
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

func smin(a, b, k float64) float64 {
	h := math.Max(k-math.Abs(a-b), 0) / k
	return math.Min(a, b) - h*h*k*0.25
}

func randomTabs() jigsawTabs {
	top := 1
	if randBelow(2) != 0 {
		top = -1
	}
	right := 1
	if randBelow(2) != 0 {
		right = -1
	}
	pool := [4]int{0, 0, 1, -1}
	bottom := pool[randBelow(4)]
	left := pool[randBelow(4)]
	if top == right && bottom != -top && left != -top {
		right = -right
	}
	return jigsawTabs{top: top, right: right, bottom: bottom, left: left}
}

func randomDistinctTabs(exclude jigsawTabs) jigsawTabs {
	for i := 0; i < 20; i++ {
		c := randomTabs()
		if c != exclude {
			return c
		}
	}
	return jigsawTabs{
		top:    -exclude.top,
		right:  -exclude.right,
		bottom: exclude.bottom,
		left:   exclude.left,
	}
}

func jigsawSDF(dx, dy float64, tabs jigsawTabs) float64 {
	const (
		bodyHalf        = 16.0
		cornerRadius    = 3.2
		tabRadius       = 6.0
		tabCenterOffset = 1.6
		smoothK         = 1.8
	)

	bx := math.Abs(dx) - (bodyHalf - cornerRadius)
	by := math.Abs(dy) - (bodyHalf - cornerRadius)
	d := math.Hypot(math.Max(bx, 0), math.Max(by, 0)) + math.Min(math.Max(bx, by), 0) - cornerRadius

	applyTab := func(cx, cy float64, sign int) {
		if sign == 0 {
			return
		}
		cd := math.Hypot(dx-cx, dy-cy) - tabRadius
		if sign == 1 {
			d = smin(d, cd, smoothK)
		} else {
			d = -smin(-d, cd, smoothK)
		}
	}

	applyTab(0, -(bodyHalf + float64(tabs.top)*tabCenterOffset), tabs.top)
	applyTab(bodyHalf+float64(tabs.right)*tabCenterOffset, 0, tabs.right)
	applyTab(0, bodyHalf+float64(tabs.bottom)*tabCenterOffset, tabs.bottom)
	applyTab(-(bodyHalf + float64(tabs.left)*tabCenterOffset), 0, tabs.left)
	return d
}

func blendRGB(base, overlay rgb, alpha float64) rgb {
	a := clamp(alpha, 0, 1)
	if a <= 0 {
		return base
	}
	inv := 1.0 - a
	return rgb{
		r: uint8(clamp(math.Round(float64(base.r)*inv+float64(overlay.r)*a), 0, 255)),
		g: uint8(clamp(math.Round(float64(base.g)*inv+float64(overlay.g)*a), 0, 255)),
		b: uint8(clamp(math.Round(float64(base.b)*inv+float64(overlay.b)*a), 0, 255)),
	}
}

func generateProceduralBackground(width, height int) [][]rgb {
	theme := themes[randBelow(len(themes))]
	pixels := make([][]rgb, height)

	phase1 := float64(randInt(0, 628)) / 100.0
	phase2 := float64(randInt(0, 628)) / 100.0
	phase3 := float64(randInt(0, 628)) / 100.0
	ribbonAmp := float64(randInt(14, 28))
	ribbonY := float64(randInt(32, 76))
	sunX := float64(randInt(48, width-48))
	sunY := float64(randInt(24, 80))
	sunR := float64(randInt(18, 32))

	type bandSpec struct {
		x0, bw float64
		col    rgb
		alpha  float64
	}
	bands := make([]bandSpec, 4)
	for i := 0; i < 4; i++ {
		col := theme.accent1
		if i%2 == 1 {
			col = theme.accent2
		}
		bands[i] = bandSpec{
			x0:    float64(-60 + i*90 + randInt(-20, 20)),
			bw:    float64(randInt(18, 34)),
			col:   col,
			alpha: float64(randInt(22, 42)) / 255.0,
		}
	}

	type bokehSpec struct {
		cx, cy, r float64
		col       rgb
		alpha     float64
		ring      bool
	}
	accents := [3]rgb{theme.accent1, theme.accent2, theme.accent3}
	bokehs := make([]bokehSpec, 7)
	for i := 0; i < 7; i++ {
		bokehs[i] = bokehSpec{
			cx:    float64(randInt(16, width-16)),
			cy:    float64(randInt(14, height-14)),
			r:     float64(randInt(14, 40)),
			col:   accents[i%3],
			alpha: float64(randInt(38, 72)) / 255.0,
			ring:  i%2 == 0,
		}
	}

	type starSpec struct {
		sx, sy, sr float64
	}
	stars := make([]starSpec, 28)
	for i := 0; i < 28; i++ {
		sr := 1.0
		if i%3 == 0 {
			sr = 2.0
		}
		stars[i] = starSpec{
			sx: float64(randInt(8, width-8)),
			sy: float64(randInt(8, int(float64(height)*0.7))),
			sr: sr,
		}
	}

	// Precompute ribbon and hills per x column
	ribbonYs := make([]float64, width)
	hill1Ys := make([]float64, width)
	hill2Ys := make([]float64, width)
	hill3Ys := make([]float64, width)
	for x := 0; x < width; x++ {
		tx := float64(x) / float64(width-1)
		ribbonYs[x] = ribbonY + math.Sin(tx*math.Pi*2.4+phase1)*ribbonAmp + math.Cos(tx*math.Pi*4.2+phase2)*5.0
		hill1Ys[x] = float64(height)*0.62 + math.Sin(tx*math.Pi*2.1+phase1)*16.0 + math.Cos(tx*math.Pi*5.0+phase2)*6.0
		hill2Ys[x] = float64(height)*0.74 + math.Sin(tx*math.Pi*2.8+phase2+1.2)*13.0 + math.Cos(tx*math.Pi*6.2+phase3)*4.0
		hill3Ys[x] = float64(height)*0.85 + math.Sin(tx*math.Pi*3.5+phase3)*9.0 + math.Cos(tx*math.Pi*7.5+phase1)*3.0
	}

	for y := 0; y < height; y++ {
		row := make([]rgb, width)
		ty := float64(y) / float64(height-1)
		for x := 0; x < width; x++ {
			tx := float64(x) / float64(width-1)

			// 1. Bilinear gradient
			topR := lerp(float64(theme.topLeft.r), float64(theme.topRight.r), tx)
			topG := lerp(float64(theme.topLeft.g), float64(theme.topRight.g), tx)
			topB := lerp(float64(theme.topLeft.b), float64(theme.topRight.b), tx)
			botR := lerp(float64(theme.bottomLeft.r), float64(theme.bottomRight.r), tx)
			botG := lerp(float64(theme.bottomLeft.g), float64(theme.bottomRight.g), tx)
			botB := lerp(float64(theme.bottomLeft.b), float64(theme.bottomRight.b), tx)
			cur := rgb{
				r: uint8(math.Round(lerp(topR, botR, ty))),
				g: uint8(math.Round(lerp(topG, botG, ty))),
				b: uint8(math.Round(lerp(topB, botB, ty))),
			}

			// 2. Soft glowing aurora ribbon + sun halo
			distRibbon := math.Abs(float64(y) - ribbonYs[x])
			if distRibbon < 26 {
				gAlpha := (1.0 - smoothstep(6, 26, distRibbon)) * (120.0 / 255.0)
				cur = blendRGB(cur, theme.accent1, gAlpha)
			}
			distSun := math.Hypot(float64(x)-sunX, float64(y)-sunY)
			if distSun < sunR*2.3 {
				haloAlpha := (1.0 - smoothstep(sunR*0.6, sunR*2.3, distSun)) * (95.0 / 255.0)
				cur = blendRGB(cur, theme.accent1, haloAlpha)
			}

			// 3. Sun core + diagonal geometric bands
			if distSun <= sunR {
				coreAlpha := (1.0 - smoothstep(sunR-1.5, sunR, distSun)) * (210.0 / 255.0)
				cur = blendRGB(cur, rgb{255, 250, 232}, coreAlpha)
			}
			shiftX := 95.0 * ty
			for _, b := range bands {
				left := b.x0 + shiftX
				if float64(x) >= left && float64(x) <= left+b.bw {
					cur = blendRGB(cur, b.col, b.alpha)
				}
			}

			// 4. Layered parallax hills
			if float64(y) >= hill1Ys[x] {
				cur = blendRGB(cur, theme.mountain1, 220.0/255.0)
			}
			if float64(y) >= hill2Ys[x] {
				cur = blendRGB(cur, theme.mountain2, 235.0/255.0)
			}
			if float64(y) >= hill3Ys[x] {
				cur = blendRGB(cur, theme.mountain3, 246.0/255.0)
			}

			// 5. Bokeh circles & rings
			for _, bk := range bokehs {
				d := math.Hypot(float64(x)-bk.cx, float64(y)-bk.cy)
				if bk.ring {
					if math.Abs(d-bk.r) <= 1.8 {
						cur = blendRGB(cur, bk.col, clamp(bk.alpha*1.6, 0, 1))
					}
				} else if d <= bk.r {
					cur = blendRGB(cur, bk.col, bk.alpha)
				}
			}

			// 6. Starlight dots
			for _, st := range stars {
				if math.Hypot(float64(x)-st.sx, float64(y)-st.sy) <= st.sr {
					cur = blendRGB(cur, rgb{255, 255, 255}, 175.0/255.0)
				}
			}

			row[x] = cur
		}
		pixels[y] = row
	}
	return pixels
}

type point struct{ x, y int }

func pickDecoyPositions(width, height, puzzleSize, targetX, targetY, count int) []point {
	minX := 16
	maxX := max(minX, width-puzzleSize-16)
	minY := SliderMinY
	maxY := max(minY, height-puzzleSize-16)
	minCenterDist := float64(puzzleSize + 6)

	occupied := []point{{targetX, targetY}}
	decoys := make([]point, 0, count)

	isFree := func(cx, cy int) bool {
		for _, o := range occupied {
			if math.Hypot(float64(cx-o.x), float64(cy-o.y)) < minCenterDist {
				return false
			}
		}
		return true
	}

	for idx := 0; idx < count; idx++ {
		var placed *point
		if idx == 0 {
			bandMinY := max(minY, targetY-14)
			bandMaxY := min(maxY, targetY+14)
			for attempt := 0; attempt < 40; attempt++ {
				cx := randInt(minX, maxX)
				cy := randInt(bandMinY, bandMaxY)
				if isFree(cx, cy) {
					p := point{cx, cy}
					placed = &p
					break
				}
			}
		}
		if placed == nil {
			for attempt := 0; attempt < 80; attempt++ {
				cx := randInt(minX, maxX)
				cy := randInt(minY, maxY)
				if isFree(cx, cy) {
					p := point{cx, cy}
					placed = &p
					break
				}
			}
		}
		if placed != nil {
			occupied = append(occupied, *placed)
			decoys = append(decoys, *placed)
		}
	}
	return decoys
}

func carveRecessedSlot(bg [][]rgb, puzzleSize, slotX, slotY int, tabs jigsawTabs) {
	half := float64(puzzleSize) / 2.0
	for ly := 0; ly < puzzleSize; ly++ {
		by := slotY + ly
		dy := float64(ly) - half
		for lx := 0; lx < puzzleSize; lx++ {
			bx := slotX + lx
			dx := float64(lx) - half
			d := jigsawSDF(dx, dy, tabs)
			coverage := clamp(0.5-d, 0, 1)
			if coverage <= 0 {
				continue
			}

			src := bg[by][bx]
			dInnerShadow := jigsawSDF(dx-2.0, dy-2.0, tabs)
			innerShadow := 0.0
			if d < 0 && dInnerShadow > -0.5 {
				innerShadow = clamp((dInnerShadow+0.5)/2.2, 0, 1) * 0.45
			}
			slotDarken := 0.56 + innerShadow*0.34
			cur := blendRGB(src, rgb{12, 18, 32}, coverage*slotDarken)

			borderBand := 1.0 - smoothstep(0, 1.35, math.Abs(d+0.35))
			if borderBand > 0 {
				cur = blendRGB(cur, rgb{255, 255, 255}, borderBand*0.55)
			}
			bg[by][bx] = cur
		}
	}
}

// GenerateSliderImages 生成滑块拼图背景图与拼图块（base64 PNG Data URI）
func GenerateSliderImages() (*SliderPuzzleResult, error) {
	width, height := SliderWidth, SliderHeight
	puzzleSize := PuzzleSize

	base := generateProceduralBackground(width, height)
	bg := make([][]rgb, height)
	for y := 0; y < height; y++ {
		bg[y] = make([]rgb, width)
		copy(bg[y], base[y])
	}

	maxX := max(SliderMinX, width-puzzleSize-16)
	maxY := max(SliderMinY, height-puzzleSize-16)
	targetX := randInt(SliderMinX, maxX)
	targetY := randInt(SliderMinY, maxY)
	tabs := randomTabs()
	half := float64(puzzleSize) / 2.0

	// 1. 雕刻真实缺口与 2 个干扰缺口
	carveRecessedSlot(bg, puzzleSize, targetX, targetY, tabs)
	for _, decoy := range pickDecoyPositions(width, height, puzzleSize, targetX, targetY, DecoyCount) {
		carveRecessedSlot(bg, puzzleSize, decoy.x, decoy.y, randomDistinctTabs(tabs))
	}

	// 2. 生成背景图 RGBA
	bgImg := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			p := bg[y][x]
			bgImg.SetRGBA(x, y, color.RGBA{R: p.r, G: p.g, B: p.b, A: 255})
		}
	}

	// 3. 渲染拼图块（白色斜角描边 + 柔和投影，使用 NRGBA 保留非预乘透明度）
	puzzleImg := image.NewNRGBA(image.Rect(0, 0, puzzleSize, puzzleSize))
	for ly := 0; ly < puzzleSize; ly++ {
		by := targetY + ly
		dy := float64(ly) - half
		for lx := 0; lx < puzzleSize; lx++ {
			bx := targetX + lx
			dx := float64(lx) - half

			d := jigsawSDF(dx, dy, tabs)
			coverage := clamp(0.5-d, 0, 1)
			src := base[by][bx]

			dShadow := jigsawSDF(dx-1.2, dy-1.8, tabs)
			shadowAlpha := 0.0
			if dShadow > -0.5 && dShadow < 3.6 {
				sNorm := clamp(1.0-math.Max(dShadow, 0)/3.6, 0, 1)
				shadowAlpha = sNorm * sNorm * 0.46
			}

			if coverage > 0 {
				pr := clamp(math.Round(float64(src.r)*1.07+8), 0, 255)
				pg := clamp(math.Round(float64(src.g)*1.07+8), 0, 255)
				pb := clamp(math.Round(float64(src.b)*1.07+8), 0, 255)

				if d > -2.0 {
					strokeStrength := smoothstep(-2.0, -0.3, d)
					lightBias := 0.72
					if dx+dy < 0 {
						lightBias = 0.92
					}
					strokeAlpha := strokeStrength * lightBias
					pr = math.Round(lerp(pr, 255, strokeAlpha))
					pg = math.Round(lerp(pg, 255, strokeAlpha))
					pb = math.Round(lerp(pb, 255, strokeAlpha))
				}

				outAlpha := coverage + shadowAlpha*(1.0-coverage)
				if outAlpha > 0 {
					invCov := 1.0 - coverage
					r := uint8(clamp(math.Round((pr*coverage+10.0*shadowAlpha*invCov)/outAlpha), 0, 255))
					g := uint8(clamp(math.Round((pg*coverage+16.0*shadowAlpha*invCov)/outAlpha), 0, 255))
					b := uint8(clamp(math.Round((pb*coverage+30.0*shadowAlpha*invCov)/outAlpha), 0, 255))
					a := uint8(clamp(math.Round(clamp(outAlpha, 0, 1)*255), 0, 255))
					puzzleImg.SetNRGBA(lx, ly, color.NRGBA{R: r, G: g, B: b, A: a})
				}
			} else if shadowAlpha > 0 {
				a := uint8(clamp(math.Round(shadowAlpha*255), 0, 255))
				puzzleImg.SetNRGBA(lx, ly, color.NRGBA{R: 10, G: 16, B: 30, A: a})
			}
		}
	}

	var bgBuf bytes.Buffer
	if err := png.Encode(&bgBuf, bgImg); err != nil {
		return nil, err
	}
	var puzzleBuf bytes.Buffer
	if err := png.Encode(&puzzleBuf, puzzleImg); err != nil {
		return nil, err
	}

	return &SliderPuzzleResult{
		BackgroundImage: "data:image/png;base64," + base64.StdEncoding.EncodeToString(bgBuf.Bytes()),
		PuzzleImage:     "data:image/png;base64," + base64.StdEncoding.EncodeToString(puzzleBuf.Bytes()),
		Width:           width,
		Height:          height,
		PuzzleSize:      puzzleSize,
		X:               targetX,
		Y:               targetY,
	}, nil
}
