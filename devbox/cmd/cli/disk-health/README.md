# Disk Health
`smartctl -a` または dmesg の出力を保存した `.log` / `.txt` ファイルから、ディスクの健康度を評価する CLI ツールです。

## 概要
`disk-health` は SMART 情報または dmesg のディスク I/O イベントを解析し、`healthy` / `warning` / `critical` / `unknown` で評価します。SMART は対象ディスク自身の情報、dmesg はカーネルが記録したシステム全体のイベントです。dmesg だけでは SMART の健康情報は評価できません。

SMART は SATA と NVMe の `smartctl -a` テキスト出力を自動判別します。形式が不明または混在する場合は `unknown` です。`PASSED` は故障がないことを保証しません。

健康度評価に加えて、取得できる場合は Rotation Rate、電源投入時間、電源投入回数、温度、読み込み量、書き込み量も出力します。この追加サマリーは `--verbose` を指定しない通常出力にも含まれます。

## フラグ一覧
| フラグ | 必須 | デフォルト値 | 説明 |
|---|---|---|---|
| `--operation` | はい | なし | 実行する操作。対応値は `assess-smart`, `assess-dmesg` |
| `--src-file` | はい | なし | `smartctl -a` または dmesg の出力を保存した `.log` / `.txt` ファイル |
| `--json` | いいえ | `false` | JSON 形式で出力 |
| `--verbose` | いいえ | `false` | 判定根拠に使った SMART 属性または dmesg 行を詳細表示 |
| `--help` | いいえ | `false` | ヘルプを表示 |

## 使用方法
```bash
go run cmd/cli/disk-health/main.go --operation=assess-smart --src-file=smart.log
```

dmesg ログを評価する場合:
```bash
go run cmd/cli/disk-health/main.go --operation=assess-dmesg --src-file=dmesg-disk.log --json
```

## 使用例
```bash
smartctl -a /dev/sdb > smart.log
go run cmd/cli/disk-health/main.go --operation=assess-smart --src-file=smart.log
```

NVMe の例:
```bash
sudo smartctl -a /dev/nvme0n1 > nvme.log
go run cmd/cli/disk-health/main.go --operation=assess-smart --src-file=nvme.log --verbose
```

`nvme_info` に予備領域、使用率、メディアエラー数などを表示します。NVMe の読み書き量は Data Units を 512,000 バイト単位で換算した値で、元の値が丸められています。

```bash
sudo dmesg > dmesg-disk.log
go run cmd/cli/disk-health/main.go --operation=assess-dmesg --src-file=dmesg-disk.log
```

## 出力例
### 成功時
```text
status: healthy
score: 100
summary: SMART情報に重大な問題は見つかりませんでした。
model: ST5000LM000-2AN170
serial_number: WCJ925F8
overall_health: PASSED
disk_info:
  rotation_rate_rpm: 5526
  power_on_hours: 87
  power_cycle_count: 159
  temperature_celsius: 30
  total_lbas_written: 3836222920
  total_bytes_written: 1964146135040
  total_lbas_read: 1647232405
  total_bytes_read: 843382991360
```

### 致命的な欠損を検出した場合
```text
status: critical
score: 20
summary: 重大な SMART 欠損指標を検出しました。速やかなバックアップと交換を推奨します。
model: WDC WD50NDZM-11BCXS1
serial_number: WD-WX12D126617N
overall_health: PASSED
findings:
- [critical] Current_Pending_Sector raw=404: 代替待ちセクタを検出しました
- [critical] Reallocated_Sector_Ct raw=0: Current_Pending_Sector=404 による代替セクタへの移し替えに失敗、ドライブが自己修復できていません
```

### JSON 出力
```json
{
  "status": "critical",
  "score": 20,
  "summary": "重大な SMART 欠損指標を検出しました。速やかなバックアップと交換を推奨します。",
  "overall_health": "PASSED",
  "model": "WDC WD50NDZM-11BCXS1",
  "serial_number": "WD-WX12D126617N",
  "disk_info": {
    "rotation_rate_rpm": 5526,
    "power_on_hours": 87,
    "power_cycle_count": 159,
    "temperature_celsius": 30,
    "total_lbas_written": 3836222920,
    "total_bytes_written": 1964146135040,
    "total_lbas_read": 1647232405,
    "total_bytes_read": 843382991360
  },
  "findings": [
    {
      "severity": "critical",
      "attribute_id": 197,
      "attribute_name": "Current_Pending_Sector",
      "raw_value": 404,
      "message": "代替待ちセクタを検出しました"
    },
    {
      "severity": "critical",
      "attribute_id": 5,
      "attribute_name": "Reallocated_Sector_Ct",
      "raw_value": 0,
      "message": "Current_Pending_Sector=404 による代替セクタへの移し替えに失敗、ドライブが自己修復できていません"
    }
  ]
}
```

### dmesg で致命的な欠損を検出した場合
```text
status: critical
score: 20
summary: dmesgログからディスクI/Oの重大エラーを検出しました。速やかなバックアップと交換を推奨します。
findings:
- [critical] sdb: critical medium error を検出しました
- [warning] sdb: FAILED Result を検出しました
- [critical] sdb: Medium Error を検出しました
- [critical] sdb: Unrecovered read error を検出しました
```

### dmesg の JSON 出力
```json
{
  "status": "critical",
  "score": 20,
  "summary": "dmesgログからディスクI/Oの重大エラーを検出しました。速やかなバックアップと交換を推奨します。",
  "findings": [
    {
      "severity": "critical",
      "device": "sdb",
      "message": "critical medium error を検出しました"
    },
    {
      "severity": "warning",
      "device": "sdb",
      "message": "FAILED Result を検出しました"
    },
    {
      "severity": "critical",
      "device": "sdb",
      "message": "Medium Error を検出しました"
    },
    {
      "severity": "critical",
      "device": "sdb",
      "message": "Unrecovered read error を検出しました"
    }
  ]
}
```

### エラー時
```text
エラー: --src-file は必須パラメータです
使用方法: disk-health --operation=assess-smart --src-file=<SMARTログファイル> [オプション]
```

## 判定基準
SMART は SATA と NVMe の形式に応じた基準で評価し、dmesg はログ内のイベントで評価します。

スコアは共通で `healthy: 100`、`warning: 60`、`critical: 20`、`unknown: 0` です。複数の条件に該当する場合は、重大度の高い `critical`、`warning` を優先します。

### SATA の SMART 判定基準
SATA の SMART 属性表を対象にします。属性の値は対象ドライブが記録した情報です。
| ステータス | 条件 |
|---|---|
| `healthy` | 全体ヘルスと属性を取得でき、注意・重大指標が検出されない |
| `warning` | 代替済みセクタ、代替イベント、CRC エラー、50℃以上 60℃未満の温度、読み取りエラー率の正規化値がしきい値に近い場合など |
| `critical` | 全体ヘルス `FAILED`、代替待ちセクタ、オフライン訂正不能セクタ、属性の `WHEN_FAILED`、読み取りエラー率の正規化値がしきい値以下、60℃以上の温度など |
| `unknown` | 注意・重大指標がなく、全体ヘルスまたは属性が不足している |

全体ヘルスまたは属性が不足していても、注意・重大指標を検出した場合はその状態を優先し、情報不足も表示します。

### NVMe の SMART 判定基準
NVMe の SMART/Health Information を対象にします。SATA の属性表とは別の項目を評価します。
| ステータス | 条件 |
|---|---|
| `healthy` | 必須項目が取得でき、以下の異常がない |
| `warning` | 累積メディア・データ整合性エラーがある、使用率が 100% 以上、または温度が 50℃以上 60℃未満 |
| `critical` | 全体ヘルスが `FAILED`、Critical Warning が非ゼロ、予備領域がしきい値未満、または温度が 60℃ 以上 |
| `unknown` | 異常がなく、全体ヘルス、Critical Warning、予備領域としきい値、使用率、メディア・データ整合性エラーのいずれかが不足 |

異常と必須項目の不足が同時にある場合は異常を優先し、不足も表示します。エラーログ件数だけでは媒体故障と判定しません。SATA と NVMe の温度しきい値は機種ごとの限界温度ではなく、ツール独自の基準です。SMART 形式を判別できない場合や SATA と NVMe の形式が混在する場合も `unknown` です。

### dmesg 判定基準
| ステータス | 条件 |
|---|---|
| `healthy` | ディスク故障に関連する dmesg イベントが検出されない。ACPI BIOS Error や I/O scheduler など、ディスク故障と無関係な行は対象外 |
| `warning` | ディスクデバイスに紐づく `I/O error`、`FAILED Result`、`failed command`、`timeout` など注意イベントがある |
| `critical` | `critical medium error`、`Medium Error`、`Unrecovered read error` など媒体エラーや回復不能な読み取りエラーがある |
| `unknown` | dmesg の評価では使用しない。入力ログが空の場合はエラーを返す |

dmesg の `healthy` は入力ログ中に対象のイベントが見つからなかったことを示します。通常 `dmesg` で取得できるのは現在の起動以降に残っているログであり、ディスクの故障がないことの保証ではありません。

## テスト
```bash
go test ./cmd/cli/disk-health ./internal/disk_health/...
```
