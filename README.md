# 艦砲発射速度シミュレーター (NAVAL GUN FCS / SFX-FCS)

艦砲の連続射撃における**装填プロセス・砲身加熱・自然冷却・オーバーヒート・熱発光・マズルフラッシュ・プロシージャル音響効果（SFX）**を統合再現するマルチプラットフォーム対応の射撃管制シミュレーター（Fire Control System）です[cite: 1, 2, 3]。

Webブラウザ単体で動作する **JavaScript (HTML5 Canvas / Web Audio API)** 版に加え、同じ物理・熱力学モデルを共有する **Go (REST APIサーバー)** 版および **Swift (Appleプラットフォーム向けエンジン)** 版で構成されています[cite: 1, 2, 3]。

---

## 主な機能

* **砲身熱力学 & オーバーヒートモデル:**
  * 射撃ごとに砲身温度が上昇し、毎秒一定の冷却速度で自然冷却されます（初期温度・最低温度 $20.0^\circ\text{C}$）[cite: 1, 2, 3]。
  * 砲身温度が $80.0^\circ\text{C}$ を超えると高温による装填効率低下（$65\%$ に減速）が発生します[cite: 2, 3]。
  * $100.0^\circ\text{C}$ に到達するとオーバーヒート状態となり強制ロックがかかり、$50.0^\circ\text{C}$ 以下に冷却されるまで射撃不能になります[cite: 1, 2, 3]。
* **黒体放射風の熱発光 & マズルフラッシュ演算:**
  * 砲身温度 $45.0^\circ\text{C} \sim 110.0^\circ\text{C}$ の範囲で発光強度（`0.0〜1.0`）を正規化し、暗赤色から橙・黄金白へと変化するRGBカラーをリアルタイム算出します[cite: 1, 2]。
  * 発砲瞬間に最大値（`1.0`）となり約 $0.15$ 秒で急速減衰するマズルフラッシュ強度を備えています[cite: 1, 2]。
* **プロシージャル音響合成 (Web Audio API / AVFoundation):**
  * 外部音声ファイルを使用せず、口径スケール（`caliberScale`）に応じた発砲音（三角波＋ローパスフィルタノイズ）、装填完了音、オーバーヒート警報音、空撃ち音をリアルタイム合成します[cite: 2, 3]。
* **兵装プリセット & カスタム調整:**
  * **76mm単装速射砲 (スーパーラピッド)** / **12.7cm単装速射砲** / **46cm三連装主砲** のプリセットに加え、スライダーによる任意パラメータ調整に対応しています[cite: 3]。

---

## コンポーネント構成

| 実装言語 | 主な役割・技術スタック |
| :--- | :--- |
| **JavaScript (`code (7).html`)** | スタンドアロンWebアプリ。HTML5 Canvas による砲塔・砲身リコイル・砲弾・煙パーティクル描画、Web Audio API 音響エンジン、1x/2x/5x倍速シミュレーション、AUTO/MANUAL（Spaceキー）射撃管制UIを搭載。 |
| **Go (`code.go`)** | `net/http` によるステートフルAPIサーバー（50ms / 20fps 更新ループ）および `go:embed` によるHTML配信。`/api/status`, `/api/fire`, `/api/reset` エンドポイントを提供。 |
| **Swift** | iOS / macOS 向けのネイティブシミュレーションコア（`SwiftNavalGunSimulator`）。`SwiftUI` 向けの `ThermalGlowColor` 変換および `AVFoundation` 連携（`NavalSoundSynthesizer`）を実装。[cite: 1, 2, 3] |

---

## 艦砲兵装プリセット諸元

| 兵装名 | 基本装填時間 | 射撃発熱量 | 自然冷却速度 | 即応弾薬数 | 口径スケール |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **76mm単装速射砲 (スーパーラピッド)** | 0.5 s | +4.5 ℃/発 | 6.0 ℃/s | 60 発 | 0.65 |
| **12.7cm単装速射砲** | 3.0 s | +15.0 ℃/発 | 3.5 ℃/s | 30 発 | 0.85 |
| **46cm三連装主砲 (1門あたり)** | 28.0 s | +35.0 ℃/発 | 1.2 ℃/s | 15 発 | 1.25 |
| **カスタム艦砲システム** | 0.1〜40.0 s | 1.0〜50.0 ℃ | 0.5〜20.0 ℃/s | 5〜200 発 | 自動算出[cite: 3] |

---

## セットアップと実行方法

### 1. JavaScript (Webスタンドアロン版)

サーバー不要で動作します。`code (7).html` を任意のモダンブラウザ（Chrome, Safari, Edge, Firefox）で直接開いてください[cite: 3]。

* **操作方法:**
  * 「シミュレーション開始」ボタンで稼働開始（Web Audio API のオーディオコンテキストが有効化されます）[cite: 3]。
  * `AUTO` モードでは装填完了ごとに自動連射、`MANUAL` モードでは画面ボタンまたは `Space` キーで単発射撃を行います[cite: 3]。

### 2. Go (バックエンドAPIサーバー版)

同ディレクトリに配信用の `ui.html` を配置した状態で実行します[cite: 1]。

```bash
# ui.html を用意（Web版HTMLをリネームして配置）
cp "code (7).html" ui.html

# サーバー起動
go run code.go
起動後、http://localhost:8080 でUIおよび以下のJSON APIが利用可能になります。
GET /api/status : 現在の砲身温度、残弾数、発光色（glowColor）、閃光強度（flashIntensity）、サウンドイベントを取得
POST /api/fire : 射撃リクエストの実行
POST /api/reset : 弾薬補充・砲身温度リセット（$20.0^\circ\text{C}$）
3. Swift (iOS / macOS アプリ組み込み)
Xcodeプロジェクト（Swift 5.5以降、iOS / macOSターゲット）に SwiftNavalGunSimulator および音源クラス NavalSoundSynthesizer・プリセット定義 GunPreset を追加し、ゲームループや Timer から step(dt:autoFire:) を呼び出して使用します。
let simulator = SwiftNavalGunSimulator(preset: .gun76mm)

// フレーム更新時 (例: 60fps -> dt = 1.0 / 60.0)
simulator.step(dt: 1.0 / 60.0, autoFire: true)

// SwiftUI での熱発光カラー取得
let barrelGlow: Color = simulator.glowColor.swiftUIColor
