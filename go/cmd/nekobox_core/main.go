// Package nekobox implements the Qt application's existing local RPC bridge.
// The executable entry point is the upstream sing-box CLI with a small overlay.
package nekobox

import (
	"fmt"
	"github.com/yinchangbo/nekoray/go/grpc_server"

	"github.com/matsuridayo/libneko/neko_common"
	"github.com/sagernet/sing-box/constant"
)

func Run() {
	fmt.Println("sing-box:", constant.Version, "NekoBox:", neko_common.Version_neko)
	neko_common.RunMode = neko_common.RunMode_NekoBox_Core
	grpc_server.RunCore(setupCore, &server{})
}
