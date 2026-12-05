import Foundation
import AVFoundation
#if canImport(SwiftUI)
import SwiftUI
#endif

/// 発光色（RGB）を表す構造体
struct ThermalGlowColor {
    let r: Double
    let g: Double
    let b: Double

    #if canImport(SwiftUI)
    var swiftUIColor: Color {
        Color(red: r, green: g, blue: b)
    }
    #endif
}

final class SwiftNavalGunSimulator {
    private let sfx = NavalSoundSynthesizer()
    private(set) var preset: GunPreset
    private(set) var currentAmmo: Int
    private(set) var barrelTemp: Double = 20.0
    private(set) var reloadTimer: Double
    private(set) var isOverheated: Bool = false
    private(set) var totalFired: Int = 0

    // 発光・閃光ステート
    private(set) var glowIntensity: Double = 0.0   // 0.0〜1.0 (熱発光)
    private(set) var flashIntensity: Double = 0.0  // 0.0〜1.0 (マズルフラッシュ)

    /// 現在の砲身温度に応じた発光色
    var glowColor: ThermalGlowColor {
        guard glowIntensity > 0 else {
            return ThermalGlowColor(r: 0.15, g: 0.15, b: 0.15)
        }
        let r = min(1.0, 0.3 + glowIntensity * 0.7)
        let g = max(0.0, min(1.0, (glowIntensity - 0.35) * 1.4))
        let b = max(0.0, min(1.0, (glowIntensity - 0.75) * 2.8))
        return ThermalGlowColor(r: r, g: g, b: b)
    }

    init(preset: GunPreset = .gun76mm) {
        self.preset = preset
        self.currentAmmo = preset.maxAmmo
        self.reloadTimer = preset.baseReloadTime
    }

    func step(dt: Double, autoFire: Bool = true) {
        // 冷却
        if barrelTemp > 20.0 {
            barrelTemp = max(20.0, barrelTemp - preset.coolingRate * dt)
        }

        // マズルフラッシュの減衰
        if flashIntensity > 0 {
            flashIntensity = max(0.0, flashIntensity - dt * 7.5)
        }

        // 熱発光強度の更新 (45℃〜110℃で 0.0〜1.0)
        glowIntensity = barrelTemp <= 45.0 ? 0.0 : min(1.0, (barrelTemp - 45.0) / 65.0)

        if isOverheated && barrelTemp <= 50.0 {
            isOverheated = false
            sfx.playReloadComplete()
        }

        if currentAmmo > 0 && !isOverheated {
            let efficiency = barrelTemp > 80.0 ? 0.65 : 1.0
            if reloadTimer < preset.baseReloadTime {
                reloadTimer = min(preset.baseReloadTime, reloadTimer + dt * efficiency)
            }
            if autoFire && reloadTimer >= preset.baseReloadTime {
                _ = fire()
            }
        }
    }

    @discardableResult
    func fire() -> Bool {
        guard currentAmmo > 0, !isOverheated, reloadTimer >= preset.baseReloadTime else {
            return false
        }
        reloadTimer = 0
        currentAmmo -= 1
        totalFired += 1
        barrelTemp += preset.heatPerShot
        flashIntensity = 1.0
        glowIntensity = barrelTemp <= 45.0 ? 0.0 : min(1.0, (barrelTemp - 45.0) / 65.0)

        sfx.playCannonFire(caliberScale: preset.caliberScale)

        if barrelTemp >= 100.0 {
            isOverheated = true
            sfx.playOverheatAlarm()
        }
        return true
    }
}
