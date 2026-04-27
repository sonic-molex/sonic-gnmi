package gnmi

import (
	"context"
	"encoding/json"
	"fmt"
	log "github.com/golang/glog"
	spb "github.com/sonic-net/sonic-gnmi/proto/gnoi"
	transutil "github.com/sonic-net/sonic-gnmi/transl_utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (srv *Server) GetOcmRaw(ctx context.Context, req *spb.GetOcmRawRequest) (*spb.GetOcmRawResponse, error) {
	ctx, err := authenticate(srv.config, ctx, "gnoi", true)
	if err != nil {
		return nil, err
	}
	log.V(1).Info("gNOI: Otn GetOcmRaw")
	log.V(1).Info("Request: ", req)

	resp := &spb.GetOcmRawResponse{
		Output: &spb.GetOcmRawResponse_Output{},
	}

	uri := fmt.Sprintf("/openconfig-channel-monitor:channel-monitors/channel-monitor[name=%s]/sonic-oc-action-ext:get-ocm-raw", req.Name)
	jsresp, err := transutil.TranslProcessAction(uri, []byte("{}"), ctx)
	if err != nil {
		return nil, status.Error(codes.Unknown, err.Error())
	}

	err = json.Unmarshal(jsresp, resp)
	if err != nil {
		return nil, status.Error(codes.Unknown, err.Error())
	}

	return resp, nil
}
