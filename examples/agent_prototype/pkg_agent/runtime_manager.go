package agent

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	runtimeapi "k8s.io/cri-api/pkg/apis/runtime/v1"
)

// RuntimeManager handles communication with the container runtime.
type RuntimeManager struct {
	runtimeClient runtimeapi.RuntimeServiceClient
	imageClient   runtimeapi.ImageServiceClient
	conn          *grpc.ClientConn
}

// NewRuntimeManager creates a new RuntimeManager connecting to the given socket.
func NewRuntimeManager(socketPath string) (*RuntimeManager, error) {
	// 1. Connect to the CRI socket
	// Typically unix:///run/containerd/containerd.sock
	addr := socketPath
	// If it doesn't have the unix:// prefix, add it or handle it.
	// For simplicity, we assume the user provides the full URI or we might need a parser.
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, addr string) (net.Conn, error) {
			// Handle unix socket path parsing if needed, but for now assuming valid address
            // The standard grpc dialer handles unix: just fine if formatted correctly.
             // However, often "unix:///..." needs careful handling.
             // Let's use a simpler dialer for unix sockets generally.
             if len(addr) > 7 && addr[:7] == "unix://" {
                 return net.Dial("unix", addr[7:])
             }
			return net.Dial("unix", addr)
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to dial runtime: %v", err)
	}

	runtimeClient := runtimeapi.NewRuntimeServiceClient(conn)
	imageClient := runtimeapi.NewImageServiceClient(conn)

	return &RuntimeManager{
		runtimeClient: runtimeClient,
		imageClient:   imageClient,
		conn:          conn,
	}, nil
}

// GetVersion returns the runtime version information.
func (rm *RuntimeManager) GetVersion(ctx context.Context) (*runtimeapi.VersionResponse, error) {
	return rm.runtimeClient.Version(ctx, &runtimeapi.VersionRequest{
        Version: "0.1.0", // We often need to assert a version we comply with
    })
}

// Close closes the connection.
func (rm *RuntimeManager) Close() error {
	return rm.conn.Close()
}
