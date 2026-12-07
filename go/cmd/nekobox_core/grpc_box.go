package nekobox

import (
	"context"
	"fmt"
	"github.com/yinchangbo/nekoray/go/grpc_server"
	"github.com/yinchangbo/nekoray/go/grpc_server/gen"

	"github.com/matsuridayo/libneko/speedtest"
	"github.com/sagernet/sing-box/experimental/v2rayapi"
)

type server struct {
	grpc_server.BaseServer
}

func (s *server) Start(_ context.Context, in *gen.LoadConfigReq) (*gen.ErrorResp, error) {
	running.Lock()
	defer running.Unlock()
	if running.core != nil {
		return &gen.ErrorResp{Error: "instance already started"}, nil
	}
	i, err := createCore([]byte(in.CoreConfig), in.StatsOutbounds)
	if err != nil {
		return &gen.ErrorResp{Error: err.Error()}, nil
	}
	running.core = i
	return &gen.ErrorResp{}, nil
}

func (s *server) Stop(_ context.Context, _ *gen.EmptyReq) (*gen.ErrorResp, error) {
	running.Lock()
	defer running.Unlock()
	if i := running.core; i != nil {
		running.core = nil
		if err := i.close(); err != nil {
			return &gen.ErrorResp{Error: err.Error()}, nil
		}
	}
	return &gen.ErrorResp{}, nil
}

func (s *server) Test(ctx context.Context, in *gen.TestReq) (out *gen.TestResp, _ error) {
	out = &gen.TestResp{}
	var err error
	defer func() {
		if err != nil {
			out.Error = err.Error()
		}
	}()
	switch in.Mode {
	case gen.TestMode_TcpPing:
		out.Ms, err = speedtest.TcpPing(in.Address, in.Timeout)
	case gen.TestMode_UrlTest, gen.TestMode_FullTest:
		i := current()
		if in.Config != nil {
			i, err = createCore([]byte(in.Config.CoreConfig), nil)
			if err != nil {
				return
			}
			defer i.close()
		}
		if i == nil {
			err = fmt.Errorf("no running core")
			return
		}
		if in.Mode == gen.TestMode_FullTest {
			return grpc_server.DoFullTest(ctx, in, i)
		}
		out.Ms, err = speedtest.UrlTest(proxyHTTPClient(i), in.Url, in.Timeout, speedtest.UrlTestStandard_RTT)
	}
	return
}

func (s *server) QueryStats(ctx context.Context, in *gen.QueryStatsReq) (*gen.QueryStatsResp, error) {
	out := &gen.QueryStatsResp{}
	if i := current(); i != nil && i.stats != nil {
		stat, err := i.stats.GetStats(ctx, &v2rayapi.GetStatsRequest{
			Name:   fmt.Sprintf("outbound>>>%s>>>traffic>>>%s", in.Tag, in.Direct),
			Reset_: true,
		})
		if err == nil {
			out.Traffic = stat.GetStat().GetValue()
		}
	}
	return out, nil
}

func (s *server) ListConnections(context.Context, *gen.EmptyReq) (*gen.ListConnectionsResp, error) {
	return &gen.ListConnectionsResp{}, nil
}
