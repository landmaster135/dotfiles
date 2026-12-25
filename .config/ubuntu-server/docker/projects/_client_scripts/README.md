# Client Scripts
## Features
### sync_nas.sh
`rclone` を用いてファイルを複製します。 NAS に配置しておけばバックアップ用途に利用できます。

サブコマンドごとに必要なオプション `--src-base`、`--dst-base`、`--log-file` でコピー元、コピー先、ログファイルを指定してください。サブコマンドごとに必須オプションが未指定または空の場合はエラーで終了します。

```bash
./sync_nas.sh --src-base /path/to/source --dst-base /path/to/destination --log-file /path/to/rclone.log dryrun target-dir
./sync_nas.sh --dst-base /path/to/destination init target-dir
./sync_nas.sh --log-file /path/to/rclone.log tail
```
