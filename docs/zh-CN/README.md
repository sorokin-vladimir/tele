# tele 文档

> 本文译自 [README.md](../README.md)，对应提交 `4e98db3`。译文与英文版不一致时，以英文版为准。本译文尚未经过母语者审校。如果发现翻译错误，欢迎[提交 issue](https://github.com/sorokin-vladimir/tele/issues)。

[🇬🇧 English](../README.md) · [🇷🇺 Русский](../ru/README.md)

安装方法和快速介绍见[主 README](../../README.zh-CN.md)。

<a id="using-tele"></a>
## 使用 tele

- [快速上手](getting-started.md)：首次启动、服务、应用密钥、从 1.11 升级
- [命令](commands.md)：所有命令及其参数
- [命令行](cli.md)：命令的退出码、JSON 输出以及命名规则
- [配置](configuration.md)：配置文件、设置面板、Telegram 的频率限制、通知、图片和头像缓存
- [快捷键](keybindings.md)：按上下文列出的全部快捷键，以及如何重新绑定
- [主题](themes.md)：主题槽位、编写自己的主题、所有颜色 token
- [媒体](media.md)：聊天内图片、语音播放、视频、GIF、发送文件
- [应用密钥](app-key.md)：它是什么，以及被 Telegram 封禁时该怎么办
- [签名的软件包](signed-packages.md)：如何替换 2.1.7 之前添加的软件源配置行

<a id="working-on-tele"></a>
## 参与开发 tele

以下文档只有英文版。

- [Development](../development.md)：从源码构建、Nix flake、升级 gotd
- [gotd workarounds](../gotd-workarounds.md)：tele 绕过了 gotd 的哪些缺陷，以及每项绕过何时可以移除
- [Translating](../translating.md)：翻译如何维护，以及译文使用的术语
