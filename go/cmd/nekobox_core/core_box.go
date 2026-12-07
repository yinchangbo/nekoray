package nekobox

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"

	"github.com/matsuridayo/libneko/neko_common"
	"github.com/matsuridayo/libneko/neko_log"
	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/experimental/v2rayapi"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json"
	M "github.com/sagernet/sing/common/metadata"
	"github.com/yinchangbo/nekoray/go/configbridge"
)

type coreInstance struct {
	*box.Box
	cancel context.CancelFunc
	stats  *v2rayapi.StatsService
}

var running struct {
	sync.RWMutex
	core *coreInstance
}

func current() *coreInstance {
	running.RLock()
	defer running.RUnlock()
	return running.core
}

type uiLog struct{}

func (uiLog) WriteMessage(_ log.Level, message string) {
	fmt.Fprintln(neko_log.LogWriter, message)
}

func createCore(data []byte, statsOutbounds []string) (*coreInstance, error) {
	data, err := configbridge.Decode(data)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(include.Context(context.Background()))
	options, err := json.UnmarshalExtendedContext[option.Options](ctx, data)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("decode sing-box configuration: %w", err)
	}
	if options.Log == nil {
		options.Log = &option.LogOptions{}
	}
	options.Log.DisableColor = true
	core, err := box.New(box.Options{Context: ctx, Options: options, PlatformLogWriter: uiLog{}})
	if err != nil {
		cancel()
		return nil, err
	}
	i := &coreInstance{Box: core, cancel: cancel}
	if len(statsOutbounds) > 0 {
		i.stats = v2rayapi.NewStatsService(option.V2RayStatsServiceOptions{Enabled: true, Outbounds: statsOutbounds})
		core.Router().AppendTracker(i.stats)
	}
	if err = core.Start(); err != nil {
		i.close()
		return nil, err
	}
	return i, nil
}

func (i *coreInstance) close() error {
	defer i.cancel()
	return i.Box.Close()
}

func (i *coreInstance) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	return i.Outbound().Default().DialContext(ctx, network, M.ParseSocksaddr(addr))
}

func proxyHTTPClient(i *coreInstance) *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	if i != nil {
		t.DialContext = i.dial
	}
	t.DisableKeepAlives = true
	return &http.Client{Transport: t}
}

func selectCore(v interface{}) *coreInstance {
	if i, ok := v.(*coreInstance); ok && i != nil {
		return i
	}
	return current()
}

func setupCore() {
	neko_log.SetupLog(50*1024, "./neko.log")
	neko_common.GetCurrentInstance = func() interface{} { return current() }
	neko_common.DialContext = func(ctx context.Context, v interface{}, network, addr string) (net.Conn, error) {
		if i := selectCore(v); i != nil {
			return i.dial(ctx, network, addr)
		}
		return neko_common.DialContextSystem(ctx, network, addr)
	}
	neko_common.DialUDP = func(ctx context.Context, v interface{}) (net.PacketConn, error) {
		if i := selectCore(v); i != nil {
			return i.Outbound().Default().ListenPacket(ctx, M.Socksaddr{})
		}
		return neko_common.DialUDPSystem(ctx)
	}
	neko_common.CreateProxyHttpClient = func(v interface{}) *http.Client {
		return proxyHTTPClient(selectCore(v))
	}
}
