# dsc-TIMEdelete

[![GitHub stars](https://img.shields.io/github/stars/ryuya0124/dsc-TIMEdelete?style=flat-square&color=e0a500)](https://github.com/ryuya0124/dsc-TIMEdelete/stargazers)
[![GitHub release downloads](https://img.shields.io/github/downloads/ryuya0124/dsc-TIMEdelete/total?style=flat-square&color=007ec6)](https://github.com/ryuya0124/dsc-TIMEdelete/releases)
[![GitHub release](https://img.shields.io/github/v/release/ryuya0124/dsc-TIMEdelete?style=flat-square&color=2da44e)](https://github.com/ryuya0124/dsc-TIMEdelete/releases/latest)

Project DIVAのScript Editorから書き出したテキストを整理するコマンドラインツールです。行頭が大文字の `TIME` で始まる行が連続したとき、各まとまりの最後の1行を残します。空行やコメント、先頭に空白がある行でまとまりが区切られます。

| 入力 | 出力 |
| --- | --- |
| `TIME(100);` | |
| `TIME(200);` | `TIME(200);` |
| `BAR(1);` | `BAR(1);` |
| `TIME(300);` | `TIME(300);` |

## 使い方

1. [Releases](https://github.com/ryuya0124/dsc-TIMEdelete/releases) から利用環境に合ったファイルをダウンロードします。
2. Script Editorでdscを開き、全文をコピーしてUTF-8のテキストファイルに保存します。
3. WindowsではPCに合わせて `windows-x64` または `windows-arm64` を選んで展開し、`dsc-TIMEdelete.exe` を起動します。Ubuntuでは端末から `./dsc-TIMEdelete`、macOSではIntel用（`macos-x64`）またはApple Silicon用（`macos-arm64`）のDMGを開き、 `dsc-TIMEdelete.command` を起動します。
4. 初回は `2` または `ja` で日本語を選びます。入力ファイルの絶対パスを貼り付けてEnterを押します。
5. `Output.txt` の内容を確認してScript Editorに貼り付けます。

| OS | Settings.ini と Output.txt の既定の保存場所 |
| --- | --- |
| Windows 11 x64・ARM64 / Ubuntu x64 | 実行ファイルと同じフォルダ |
| macOS Intel（x64）・Apple Silicon（ARM64） | `~/Documents/dsc-TIMEdelete` |

**既存の出力ファイルは上書きされます。** 入力、出力、設定にはそれぞれ別のファイルを指定してください。UTF-8のBOM、改行形式、末尾の改行の有無は保持されます。元のdscバイナリは直接読み込めません。

## コマンド例 / Command line

```sh
dsc-TIMEdelete input.txt --output Output.txt --language ja
dsc-TIMEdelete --language en -o "result file.txt" "input file.txt"
```

言語は `Settings.ini` に保存されます。設定を変更するには `--language ja` または `--language en` を指定します。

## English

Export the script as UTF-8 text from Project DIVA Script Editor. Run the tool, choose English with `1` or `en`, and paste the input path. Copy the resulting text back into Script Editor. Each run of lines beginning with uppercase `TIME` is reduced to its final line.

The default output is `Output.txt` beside the executable on Windows and Ubuntu, or in `~/Documents/dsc-TIMEdelete` on macOS. An existing output file is replaced. Use separate input, output and settings files. The examples above show how to select a destination and save a language preference.

[ビルドとテスト / Build](DEVELOPMENT.md) · [作者 / Author](https://x.com/_ryuya_0124) · [License](LICENSE)

## 開発を応援する / Support development

このプロジェクトが役に立ったら、[GitHub Sponsors](https://github.com/sponsors/ryuya0124) で開発を応援していただけるとうれしいです。

If this project helps you, consider supporting my work on [GitHub Sponsors](https://github.com/sponsors/ryuya0124).

[![開発を応援する / Support development](https://img.shields.io/badge/Sponsor-EA4AAA?style=for-the-badge&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/ryuya0124)
