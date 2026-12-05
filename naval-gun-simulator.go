package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sync"
	"time"
)

//go:embed ui.html
var embeddedUI []byte

type GunState struct {
	mu             sync.Mutex
	Name           string  `json:"name"`
	BaseReloadTime float64 `json:"baseReloadTime"`
	HeatPerShot    float64 `json:"heatPerShot"`
	CoolingRate    float64 `json:"coolingRate"`
	MaxAmmo        int     `json:"maxAmmo"`
	CurrentAmmo    int     `json:"currentAmmo"`
	BarrelTemp     float64 `json:"barrelTemp"`
	IsOverheated   bool    `json:"isOverheated"`
	TotalFired     int     `json:"totalFired"`
	CaliberScale   float64 `json:"caliberScale"`
	LastSoundEvent string  `json:"lastSoundEvent"`

	// 発光・閃光パラメータ
	GlowIntensity  float64 `json:"glowIntensity"`  // 0.0〜1.0 (砲身の熱発光強度)
	GlowColor      string  `json:"glowColor"`      // CSSカラーコード (#rrggbb)
	FlashIntensity float64 `json:"flashIntensity"` // 0.0〜1.0 (発砲時のマズルフラッシュ)
}

func NewGunState() *GunState {
	g := &GunState{
		Name:           "76mm単装速射砲 (スーパーラピッド)",
		BaseReloadTime: 0.5,
		HeatPerShot:    4.5,
		CoolingRate:    6.0,
		MaxAmmo:        60,
		CurrentAmmo:    60,
		BarrelTemp:     20.0,
		CaliberScale:   0.65,
		LastSoundEvent: "standby",
	}
	g.updateGlow()
	return g
}

// 砲身温度から発光強度とRGBカラーを算出 (45℃付近から赤熱し始め、100℃で白熱)
func (g *GunState) updateGlow() {
	if g.BarrelTemp <= 45.0 {
		g.GlowIntensity = 0.0
		g.GlowColor = "#222222"
		return
	}

	// 45℃〜110℃を 0.0〜1.0 に正規化
	intensity := math.Min(1.0, (g.BarrelTemp-45.0)/65.0)
	g.GlowIntensity = math.Round(intensity*1000) / 1000

	// 黒体放射風のグラデーション (暗赤 -> 橙 -> 黄金白)
	r := int(math.Min(255, 80+intensity*175))
	green := int(math.Max(0, math.Min(255, (intensity-0.35)*360)))
	b := int(math.Max(0, math.Min(255, (intensity-0.75)*700)))
	g.GlowColor = fmt.Sprintf("#%02x%02x%02x", r, green, b)
}

func (g *GunState) StepAndFire(dt float64, wantFire bool) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// 冷却処理
	if g.BarrelTemp > 20.0 {
		g.BarrelTemp = math.Max(20.0, g.BarrelTemp-g.CoolingRate*dt)
	}

	// マズルフラッシュの急速減衰 (約0.15秒で消灯)
	if g.FlashIntensity > 0 {
		g.FlashIntensity = math.Max(0.0, g.FlashIntensity-dt*7.0)
	}

	if g.IsOverheated && g.BarrelTemp <= 50.0 {
		g.IsOverheated = false
		g.LastSoundEvent = "reload_ready"
	}

	if wantFire && g.CurrentAmmo > 0 && !g.IsOverheated {
		g.CurrentAmmo--
		g.TotalFired++
		g.BarrelTemp += g.HeatPerShot
		g.FlashIntensity = 1.0 // 発砲閃光を最大に

		if g.BarrelTemp >= 100.0 {
			g.IsOverheated = true
			g.LastSoundEvent = "overheat_alarm"
		} else {
			g.LastSoundEvent = "cannon_boom"
		}
	} else if wantFire {
		g.LastSoundEvent = "dry_click"
	}

	g.updateGlow()
}

func main() {
	gun := NewGunState()
	// 発光・フラッシュを滑らかにするため 50ms (20fps) 更新に変更
	ticker := time.NewTicker(50 * time.Millisecond)
	go func() {
		for range ticker.C {
			gun.StepAndFire(0.05, false)
		}
	}()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(embeddedUI)
	})

	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		gun.mu.Lock()
		defer gun.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(gun)
	})

	http.HandleFunc("/api/fire", func(w http.ResponseWriter, r *http.Request) {
		gun.StepAndFire(0.0, true)
		gun.mu.Lock()
		defer gun.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(gun)
	})

	http.HandleFunc("/api/reset", func(w http.ResponseWriter, r *http.Request) {
		gun.mu.Lock()
		gun.CurrentAmmo = gun.MaxAmmo
		gun.BarrelTemp = 20.0
		gun.IsOverheated = false
		gun.TotalFired = 0
		gun.FlashIntensity = 0.0
		gun.LastSoundEvent = "reload_ready"
		gun.updateGlow()
		gun.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, `{"ok":true}`)
	})

	addr := ":8080"
	log.Printf("Naval Gun FCS Server listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
