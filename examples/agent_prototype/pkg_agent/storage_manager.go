package agent

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// StorageManager handles communication with CSI drivers.
type StorageManager struct {
	nodeClient csi.NodeClient
	conn       *grpc.ClientConn
}

// NewStorageManager creates a new StorageManager connecting to the given CSI socket.
func NewStorageManager(socketPath string) (*StorageManager, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, socketPath,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, addr string) (net.Conn, error) {
			if len(addr) > 7 && addr[:7] == "unix://" {
				return net.Dial("unix", addr[7:])
			}
			return net.Dial("unix", addr)
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to dial CSI driver: %v", err)
	}

	nodeClient := csi.NewNodeClient(conn)

	return &StorageManager{
		nodeClient: nodeClient,
		conn:       conn,
	}, nil
}

// NodePublishVolume mounds a volume to a target path.
// This is a simplified wrapper. Real implementation needs capabilities check, etc.
func (sm *StorageManager) NodePublishVolume(ctx context.Context, volumeID, targetPath string, volumeCapability *csi.VolumeCapability) error {
    req := &csi.NodePublishVolumeRequest{
        VolumeId: volumeID,
        TargetPath: targetPath,
        VolumeCapability: volumeCapability,
    }
    
    _, err := sm.nodeClient.NodePublishVolume(ctx, req)
    return err
}

// Close closes the connection.
func (sm *StorageManager) Close() error {
	return sm.conn.Close()
}
