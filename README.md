# NekoBox For PC

Qt based cross-platform GUI proxy configuration manager (backend: sing-box)

Support Windows / Linux out of the box now.

基于 Qt 的跨平台代理配置管理器 (后端 sing-box)

目前支持 Windows / Linux 开箱即用

## 下载 / Download

### GitHub Releases (Portable ZIP)

便携格式，无安装器。转到 Releases 下载预编译的二进制文件，解压后即可使用。

[![GitHub All Releases](https://img.shields.io/github/downloads/Matsuridayo/nekoray/total?label=downloads-total&logo=github&style=flat-square)](https://github.com/Matsuridayo/nekoray/releases)

[下载 / Download](https://github.com/Matsuridayo/nekoray/releases)

[安装包的说明，如果你不知道要下载哪一个](https://github.com/MatsuriDayo/nekoray/wiki/Installation-package-description)

### Package

#### AUR

- [nekoray](https://aur.archlinux.org/packages/nekoray)
- [nekoray-git](https://aur.archlinux.org/packages/nekoray-git)

#### archlinuxcn

- [nekoray](https://github.com/archlinuxcn/repo/tree/master/archlinuxcn/nekoray)
- [nekoray-git](https://github.com/archlinuxcn/repo/tree/master/archlinuxcn/nekoray-git)

#### Scoop Extras

`scoop install nekoray`

## 更改记录 & 发布频道 / Changelog & Telegram Channel

https://t.me/Matsuridayo

## 项目主页 & 文档 / Homepage & Documents

https://matsuridayo.github.io

## 代理 / Proxy

- SOCKS (4/4a/5)
- HTTP(S)
- Shadowsocks
- VMess
- VLESS
- Trojan
- TUIC ( sing-box )
- NaïveProxy ( Custom Core )
- Hysteria2 ( Custom Core or sing-box )
- Custom Outbound
- Custom Config
- Custom Core

## 订阅 / Subscription

- Raw: some widely used formats (like Shadowsocks, Clash and v2rayN)
- 原始格式: 一些广泛使用的格式 (如 Shadowsocks、Clash 和 v2rayN)

## 运行参数

[运行参数](docs/RunFlags.md)

## Windows 运行

若提示 DLL 缺失，无法运行，请下载 安装 [微软 C++ 运行库](https://aka.ms/vs/17/release/vc_redist.x64.exe)

## Linux 运行

[Linux 运行教程](docs/Run_Linux.md)

## 编译教程 / Compile Tutorial

请看 [技术文档 / Technical documentation](https://github.com/MatsuriDayo/nekoray/tree/main/docs)

## 捐助 / Donate

如果这个项目对您有帮助，可以通过捐赠的方式帮助我们维持这个项目。

捐赠满等额 50 USD 可以在「[捐赠榜](https://mtrdnt.pages.dev/donation_list)」显示头像，如果您未被添加到这里，欢迎联系我们补充。

Donations of 50 USD or more can display your avatar on the [Donation List](https://mtrdnt.pages.dev/donation_list). If you are not added here, please contact us to add it.

USDT TRC20

`TRhnA7SXE5Sap5gSG3ijxRmdYFiD4KRhPs`

XMR

`49bwESYQjoRL3xmvTcjZKHEKaiGywjLYVQJMUv79bXonGiyDCs8AzE3KiGW2ytTybBCpWJUvov8SjZZEGg66a4e59GXa6k5`

## Credits

Core:

- [v2fly/v2ray-core](https://github.com/v2fly/v2ray-core) ( < 3.10 )
- [MatsuriDayo/Matsuri](https://github.com/MatsuriDayo/Matsuri) ( < 3.10 )
- [MatsuriDayo/v2ray-core](https://github.com/MatsuriDayo/v2ray-core) ( < 3.10 )
- [XTLS/Xray-core](https://github.com/XTLS/Xray-core) ( 3.10 <= Version <= 3.26 )
- [MatsuriDayo/Xray-core](https://github.com/MatsuriDayo/Xray-core) ( 3.10 <= Version <= 3.26 )
- [SagerNet/sing-box](https://github.com/SagerNet/sing-box)
- [Matsuridayo/sing-box-extra](https://github.com/MatsuriDayo/sing-box-extra)

Gui:

- [Qv2ray](https://github.com/Qv2ray/Qv2ray)
- [Qt](https://www.qt.io/)
- [protobuf](https://github.com/protocolbuffers/protobuf)
- [yaml-cpp](https://github.com/jbeder/yaml-cpp)
- [zxing-cpp](https://github.com/nu-book/zxing-cpp)
- [QHotkey](https://github.com/Skycoder42/QHotkey)
- [AppImageKit](https://github.com/AppImage/AppImageKit)

## 单内核维护分支：sing-box 1.14

- 网络功能由一个 `nekobox_core` 执行。它使用锁定的官方 sing-box 稳定版源码和官方桌面构建功能集；没有 Xray、旧 sing-box 或 Neko 专用 TLS 分叉随包运行。GUI 的本地 RPC 只是一层适配。TUN 固定使用同一个核心进程。
- **常用节点**继续使用原有编辑器和订阅。VLESS REALITY 链接或 Clash 节点标记 ML-KEM 时使用 Chrome 指纹；`pbk`、`sid`、SNI、UUID 和 flow 保留。旧 GUI 生成的 DNS、路由、TUN、FakeIP 和 GeoIP/Geosite 规则在提交到内核前转换；旧 Geo 规则改用 SagerNet SRS，不再依赖旧的 `.db` 文件。DNS 的全局地址族偏好和拨号解析偏好会保留；不兼容的旧分流规则级 prefer 选项不再输出，only 选项转换为相应查询类型的空回应。
- **高级 → 完整 sing-box 配置**可打开或粘贴原生 JSON/JSONC、调用当前内核校验、复制当前内核生成的 JSON Schema。高级配置原样交给上游解析器，不受常用节点面板的字段限制。可配置上游支持的 endpoints、services、网络命名空间及其他高级选项；实际可用性取决于平台、权限和上游构建选项。相对路径按应用工作目录解析，导入文件有相对路径时请改用绝对路径或把资源放在应用配置目录。
- 以前的自定义 **Extra Core** 不再运行，也不会自动猜测外部程序配置的等价写法。保留原资料，可另建原生 outbound 或完整配置。旧版手写的整份 JSON 请按[上游迁移指南](https://sing-box.sagernet.org/migration/)改好后再导入；自动转换仅针对本项目生成的配置。
- 维护时要同步修改 `libs/get_source_env.sh` 的版本和 commit，以及 `go/go.mod` 的版本。构建使用官方 `cmd/sing-box`，仅叠加 `go/cli/main.go.in` 以接入桌面 RPC，保留上游 CLI 命令。CI 的 Xray 仅用于提供本地 REALITY 测试服务端，不是构建产物；CI 的 Windows artifact 仅为内核，不是整套 GUI 安装包。
- 建议先用独立目录和备份资料测试，不要覆盖旧版。新增版本仍应单独验收 Windows GUI、系统代理、管理员 TUN 和真实订阅。
