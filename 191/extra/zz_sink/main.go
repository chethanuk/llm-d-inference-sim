package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"net"
	"os"

	col "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
)

type sink struct{ col.UnimplementedTraceServiceServer }

func (sink) Export(_ context.Context, r *col.ExportTraceServiceRequest) (*col.ExportTraceServiceResponse, error) {
	for _, rs := range r.ResourceSpans {
		for _, ss := range rs.ScopeSpans {
			for _, s := range ss.Spans {
				id := ""
				for _, a := range s.Attributes {
					if a.Key == "gen_ai.request.id" {
						id = a.Value.GetStringValue()
					}
				}
				fmt.Printf("SPAN %s %s %s %s\n", s.Name, id, hex.EncodeToString(s.TraceId), hex.EncodeToString(s.ParentSpanId))
			}
		}
	}
	return &col.ExportTraceServiceResponse{}, nil
}

func main() {
	l, err := net.Listen("tcp", "127.0.0.1:"+os.Args[1])
	if err != nil {
		panic(err)
	}
	g := grpc.NewServer()
	col.RegisterTraceServiceServer(g, sink{})
	panic(g.Serve(l))
}
