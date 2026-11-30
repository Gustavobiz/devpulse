package main

import (
	"context"
	"testing"
	"time"

	buscav1 "github.com/gustavobiz/devpulse/services/busca/gen/devpulse/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestBuscarIssues_Sucesso(t *testing.T) {
	srv := &servidorBusca{}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req := &buscav1.BuscarIssuesRequest{
		Termo:  "quarkus",
		Limite: 1,
	}

	res, err := srv.BuscarIssues(ctx, req)
	if err != nil {
		t.Fatalf("Esperava sucesso, obteve erro: %v", err)
	}

	if len(res.GetIssues()) != 1 {
		t.Fatalf("Esperava 1 issue, obteve %d", len(res.GetIssues()))
	}
}

func TestBuscarIssues_ContextoCancelado(t *testing.T) {
	srv := &servidorBusca{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := &buscav1.BuscarIssuesRequest{Termo: "test"}
	_, err := srv.BuscarIssues(ctx, req)

	if err == nil {
		t.Fatal("Esperava erro de tempo limite excedido, obteve nil")
	}

	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.DeadlineExceeded {
		t.Fatalf("Esperava codigo %v, obteve %v", codes.DeadlineExceeded, st.Code())
	}
}