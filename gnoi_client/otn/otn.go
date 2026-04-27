package otn

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/sonic-net/sonic-gnmi/gnoi_client/config"
	"github.com/sonic-net/sonic-gnmi/gnoi_client/utils"
	pb "github.com/sonic-net/sonic-gnmi/proto/gnoi"
	"google.golang.org/grpc"
)

func GetOcmRaw(conn *grpc.ClientConn, ctx context.Context) {
	fmt.Println("Otn GetOcmRaw")
	ctx = utils.SetUserCreds(ctx)
	sc := pb.NewOtnServiceClient(conn)
	req := &pb.GetOcmRawRequest{}
	json.Unmarshal([]byte(*config.Args), req)

	resp, err := sc.GetOcmRaw(ctx, req)
	if err != nil {
		panic(err.Error())
	}
	respstr, err := json.Marshal(resp)
	if err != nil {
		panic(err.Error())
	}
	fmt.Println(string(respstr))
}
