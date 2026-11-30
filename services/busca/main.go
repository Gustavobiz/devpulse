package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	buscav1 "github.com/gustavobiz/devpulse/services/busca/gen/devpulse/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type servidorBusca struct {
	buscav1.UnimplementedServicoDeBuscaServer
}

func (s *servidorBusca) BuscarIssues(ctx context.Context, req *buscav1.BuscarIssuesRequest) (*buscav1.BuscarIssuesResponse, error) {
	select {
	case <-ctx.Done():
		return nil, status.Error(codes.DeadlineExceeded, "tempo limite excedido ao processar a busca")
	default:
	}

	termo := strings.TrimSpace(req.GetTermo())
	if termo == "" {
		return nil, status.Error(codes.InvalidArgument, "o termo de busca nao pode ser vazio")
	}

	select {
	case <-time.After(50 * time.Millisecond):
	case <-ctx.Done():
		return nil, status.Error(codes.DeadlineExceeded, "tempo limite excedido durante a execução")
	}

	issues := []*buscav1.BuscarIssuesResponse_IssueDTO{
		{
			Id:          "101",
			Titulo:      fmt.Sprintf("Corrigir bug no componente (%s)", termo),
			Url:         "https://github.com/gustavobiz/devpulse/issues/101",
			Repositorio: "devpulse/api-quarkus",
		},
		{
			Id:          "102",
			Titulo:      fmt.Sprintf("Implementar testes para (%s)", termo),
			Url:         "https://github.com/gustavobiz/devpulse/issues/102",
			Repositorio: "devpulse/busca",
		},
	}

	limite := int(req.GetLimite())
	if limite > 0 && limite < len(issues) {
		issues = issues[:limite]
	}

	return &buscav1.BuscarIssuesResponse{Issues: issues}, nil
}

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "50051"
	}

	lis, err := net.Listen("tcp", ":"+porta)
	if err != nil {
		log.Fatalf("Falha ao escutar na porta %s: %v", porta, err)
	}

	grpcServer := grpc.NewServer()

	srv := &servidorBusca{}
	buscav1.RegisterServicoDeBuscaServer(grpcServer, srv)

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	reflection.Register(grpcServer)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Servidor gRPC de Busca rodando na porta :%s...", porta)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Erro ao executar servidor gRPC: %v", err)
		}
	}()

	<-stop
	log.Println("Encerrando servidor gRPC com segurança...")
	grpcServer.GracefulStop()
	log.Println("Servidor gRPC encerrado.")
}