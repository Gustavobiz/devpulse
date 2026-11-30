package br.ufrn.dim0547.adaptadores.grpc;

import br.ufrn.dim0547.busca.v1.BuscarIssuesRequest;
import br.ufrn.dim0547.busca.v1.BuscarIssuesResponse;
import br.ufrn.dim0547.busca.v1.ServicoDeBuscaGrpc;
import io.quarkus.grpc.GrpcClient;
import io.smallrye.common.annotation.Blocking;
import jakarta.enterprise.context.ApplicationScoped;
import org.jboss.logging.Logger;

import java.util.Collections;
import java.util.List;
import java.util.concurrent.TimeUnit;

@ApplicationScoped
public class ClienteBuscaGrpc {

    private static final Logger LOG = Logger.getLogger(ClienteBuscaGrpc.class);

    @GrpcClient("busca")
    ServicoDeBuscaGrpc.ServicoDeBuscaBlockingStub stub;

    @Blocking
    public List<BuscarIssuesResponse.IssueDTO> buscarIssuesComTimeout(String termo, int limite) {
        try {
            var response = stub.withDeadlineAfter(500, TimeUnit.MILLISECONDS)
                    .buscarIssues(BuscarIssuesRequest.newBuilder()
                            .setTermo(termo)
                            .setLimite(limite)
                            .build());
            return response.getIssuesList();
        } catch (Exception e) {
            LOG.warnv("Falha ou timeout ao comunicar com o servico gRPC de busca (Go): {0}", e.getMessage());
            return Collections.emptyList();
        }
    }
}