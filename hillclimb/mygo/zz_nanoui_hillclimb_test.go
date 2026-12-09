//go:build darwin && nanoui_hillclimb

// Copied into mygo's ui package by nanoui's hill-climb tool (tag
// nanoui_hillclimb). It runs the scenes of hillclimb/src/scenes.zig through
// mygo's own frames, without a window: the view builds, lays out and
// paints into a scene as in a window, then mygo's Metal renderer draws the
// scene into a texture. Nothing shows on screen.
package ui

import (
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"os"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/gpu/metal"
	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

var (
	hcTime  = NewSignal(float32(0))
	hcFrame = NewSignal(0)
	hcRound = NewSignal(0)
	hcRows  *ListElement[int, int]
)

var hcLines = [...]string{
	"Springs keep their speed when the target turns",
	"Tweens ease from where they are, not from the start",
	"Presence waits for a box to leave before it is gone",
	"Layout glides a shuffled row to its new place",
	"Letters enter one after another, then sit still",
}

var hcSpring = &Transition{Animation: Animation{Spring: SpringOptions{Stiffness: 240, Damping: 26}}, Colors: true, Pose: true}

func hcView(name string) func() {
	switch name {
	case "boxes":
		return hcBoxes
	case "text":
		return hcText
	case "scroll":
		return hcScroll
	case "list":
		return hcList
	case "dashboard":
		return hcDashboard
	case "springs":
		return hcSprings
	case "letters":
		return hcLetters
	}
	return nil
}

func hcBoxes() {
	Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(10), style.Gap(4)).Children(func() {
		for r := 0; r < 20; r++ {
			Row().Style(style.Gap(4)).Children(func() {
				for col := 0; col < 30; col++ {
					i := float32(r*30 + col)
					Box().Style(
						style.Width(24), style.Height(24), style.Radius(6),
						style.Background(func() style.Color {
							return hcHSL(float32(math.Mod(float64(hcTime.Get()*60+i*3), 360)))
						}),
						style.Shadow(style.BoxShadow{Y: 2, Blur: 4, Color: style.RGBA(0, 0, 0, 0.2)}),
						style.Y(func() float32 { return 6 * float32(math.Sin(float64(hcTime.Get()*3+i*0.1))) }),
					)
				}
			})
		}
	})
}

func hcText() {
	Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(10), style.Gap(6)).Children(func() {
		for r := 0; r < 15; r++ {
			Row().Style(style.Gap(4)).Children(func() {
				for col := 0; col < 20; col++ {
					i := r*20 + col
					Box().Style(style.Width(40)).Children(func() {
						Text(func() string { return strconv.Itoa((hcFrame.Get()*7 + i*13) % 10000) }).Style(style.FontSize(13))
					})
				}
			})
		}
	})
}

func hcScroll() {
	const rowH, rows = 28, 1000
	Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Children(func() {
		Column().Style(style.Y(func() float32 {
			return -float32(math.Mod(float64(hcTime.Get()*600), rowH*rows-640))
		})).Children(func() {
			for i := 0; i < rows; i++ {
				Row().Style(style.Height(rowH), style.Padding(0, 12), style.Gap(8)).Children(func() {
					Text("Row " + strconv.Itoa(i) + " — a line of a long list").Style(style.FontSize(13))
					Spacer()
					Text(strconv.Itoa(i * 7 % 100)).Style(style.FontSize(12))
				})
			}
		})
	})
}

// hcList is a virtual list of 100 000 rows, scrolled to another row each frame.
func hcList() {
	const rows = 100_000
	items := make([]int, rows)
	for i := range items {
		items[i] = i
	}
	hcRows = List(items, func(i int) int { return i }, func(i int, _ ListRow) {
		Row().Style(style.Height(28), style.Padding(0, 12), style.Gap(8)).Children(func() {
			Text("Row " + strconv.Itoa(i) + " — a line of a long list").Style(style.FontSize(13))
			Spacer()
			Text(strconv.Itoa(i * 7 % 100)).Style(style.FontSize(12))
		})
	}).RowHeight(28).Style(style.Width(style.Fill), style.Height(style.Fill))
}

func hcDashboard() {
	Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(12)).Children(func() {
		for r := 0; r < 3; r++ {
			Row().Style(style.Gap(12)).Children(func() {
				for col := 0; col < 4; col++ {
					i := r*4 + col
					v := func() float32 { return 0.5 + 0.5*float32(math.Sin(float64(hcTime.Get()*2+float32(i)))) }
					Column().Style(
						style.Width(200), style.Padding(14), style.Gap(8), style.Radius(12), style.Background(style.RGB(255, 255, 255)),
						style.Shadow(style.BoxShadow{Y: 4, Blur: 16, Color: style.RGBA(0, 0, 0, 0.12)}),
					).Children(func() {
						Text("Metric " + strconv.Itoa(i)).Style(style.FontSize(13))
						Text(func() string { return strconv.Itoa(int(v() * 1000)) }).Style(style.FontSize(28), style.FontWeight(style.Bold))
						Box().Style(style.Width(172), style.Height(6), style.Radius(3), style.Background(style.RGB(224, 224, 229))).Children(func() {
							Box().Style(style.Width(func() float32 { return 172 * v() }), style.Height(6), style.Radius(3), style.Background(style.RGB(10, 132, 255)))
						})
						Text(func() string { return "updated " + strconv.Itoa(hcFrame.Get()%60) + "s ago" }).Style(style.FontSize(11))
					})
				}
			})
		}
	})
}

func hcSprings() {
	Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8), style.Gap(2)).Children(func() {
		for r := 0; r < 40; r++ {
			Row().Style(style.Gap(2)).Children(func() {
				for col := 0; col < 50; col++ {
					i := float32(r*50 + col)
					Box().Style(
						style.Width(14), style.Height(14), style.Radius(3),
						style.Background(func() style.Color {
							return hcHSL(float32(math.Mod(float64(hcTime.Get()*60+i*3), 360)))
						}),
						style.Y(func() float32 { return 4 * float32(math.Sin(float64(hcTime.Get()*3+i*0.1))) }),
						Animate(hcSpring),
					)
				}
			})
		}
	})
}

func hcLetters() {
	Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(10)).Children(func() {
		for _, line := range hcLines {
			letters := []rune(line)
			Row().Children(func() {
				For(func() []int {
					keys := make([]int, len(letters))
					for n := range keys {
						keys[n] = hcRound.Get()*len(letters) + n
					}
					return keys
				}, func(key int) int { return key }, func(key int) {
					n := key % len(letters)
					letter := string(letters[n])
					if letter == " " {
						letter = " "
					}
					enter := &Transition{Animation: Animation{Duration: 250 * time.Millisecond, Ease: EaseOut, Delay: time.Duration(n) * 12 * time.Millisecond}}
					Text(letter).Style(style.FontSize(16), style.Enter(style.Opacity(0), style.Y(8)), Animate(enter))
				})
			})
		}
	})
}

func hcDrawItems(s *scene.Scene) int {
	n := 0
	for _, op := range s.Ops {
		switch op.Kind {
		case scene.OpGlyphs:
			n += int(op.End - op.Start)
		case scene.OpPushClip, scene.OpPopClip:
		default:
			n++
		}
	}
	return n
}

func hcHSL(h float32) style.Color {
	sat, l := float32(0.7), float32(0.55)
	f := func(n float32) uint8 {
		k := float32(math.Mod(float64(n+h/30), 12))
		a := sat * min(l, 1-l)
		return uint8(255 * (l - a*max(-1, min(min(k-3, 9-k), 1))))
	}
	return style.RGB(f(0), f(8), f(4))
}

func cpuNow() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func median(xs []float64) float64 {
	sorted := slices.Clone(xs)
	slices.Sort(sorted)
	return sorted[len(sorted)/2]
}

func p95(xs []float64) float64 {
	sorted := slices.Clone(xs)
	slices.Sort(sorted)
	return sorted[len(sorted)*95/100]
}

func TestNanouiHillclimb(t *testing.T) {
	name := os.Getenv("HILLCLIMB_SCENE")
	frames, _ := strconv.Atoi(os.Getenv("HILLCLIMB_FRAMES"))
	if frames <= 0 {
		frames = 300
	}
	const w, h, scale = 900, 640, 2
	view := hcView(name)
	if view == nil {
		t.Fatalf("hillclimb: no scene %q", name)
	}
	tt := NewTester(view, w, h)
	tt.SetScale(scale)
	off, err := metal.NewOffscreen(w*scale, h*scale)
	if err != nil {
		t.Skip("no Metal:", err)
	}
	defer off.Release()
	var frameMs, encodeMs, gpuMs []float64
	var cpu0 time.Duration
	const warmup = 30
	for i := 0; i < warmup+frames; i++ {
		if i == warmup {
			cpu0 = cpuNow()
		}
		t0 := time.Now()
		hcFrame.Set(i)
		hcTime.Set(float32(i) / 120)
		hcRound.Set(i / 45)
		if hcRows != nil {
			hcRows.ScrollTo((i*3)%(100_000-40), style.Start)
		}
		tt.frameAt(tt.now.Add(time.Second / 120))
		ft := time.Since(t0)
		gpu, err := off.Render(tt.scene())
		if err != nil {
			t.Fatal(err)
		}
		if i >= warmup {
			frameMs = append(frameMs, float64(ft.Microseconds())/1000)
			encodeMs = append(encodeMs, float64(off.Encoded().Microseconds())/1000)
			gpuMs = append(gpuMs, float64(gpu.Microseconds())/1000)
		}
	}
	cpu := cpuNow() - cpu0
	if path := os.Getenv("HILLCLIMB_PNG"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	out, _ := json.Marshal(map[string]any{
		"fw": "mygo", "scene": name, "frames": frames,
		"frame_ms": median(frameMs), "frame_p95": p95(frameMs),
		"encode_ms": median(encodeMs), "gpu_ms": median(gpuMs),
		"cpu_ms": float64(cpu.Microseconds()) / 1000 / float64(frames),
		"ops":    hcDrawItems(tt.scene()),
	})
	fmt.Println("HILLCLIMB " + string(out))
}
