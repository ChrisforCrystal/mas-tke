package agent

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"

	"github.com/containernetworking/cni/libcni"
	"github.com/containernetworking/cni/pkg/types"
)

// NetworkManager handles CNI plugin execution.
type NetworkManager struct {
	cniConfig     libcni.CNI
	netConfigPath string
}

// NewNetworkManager creates a new NetworkManager reading configs from the given directory.
func NewNetworkManager(netConfigPath string) *NetworkManager {
	return &NetworkManager{
		cniConfig:     libcni.NewCNIConfig(filepath.SplitList(netConfigPath), nil),
		netConfigPath: netConfigPath,
	}
}

// loadNetConf loads the first lexicographically sorted CNI config from the directory.
func (nm *NetworkManager) loadNetConf() (*libcni.NetworkConfigList, error) {
	files, err := libcni.ConfFiles(nm.netConfigPath, []string{".conf", ".conflist", ".json"})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no CNI config files found in %s", nm.netConfigPath)
	}
	sort.Strings(files)

	// Just pick the first one for MVP
	confList, err := libcni.ConfListFromFile(files[0])
	if err != nil {
		// Try single config
		conf, err := libcni.ConfFromFile(files[0])
		if err != nil {
			return nil, err
		}
		confList, err = libcni.ConfListFromConf(conf)
        if err != nil {
            return nil, err
        }
	}
	return confList, nil
}

// SetUpPodNetwork configures networking for a Pod in the given netns.
func (nm *NetworkManager) SetUpPodNetwork(ctx context.Context, podName, podNamespace, podID, netnsPath string) (*types.Result, error) {
	confList, err := nm.loadNetConf()
	if err != nil {
		return nil, err
	}

	rtConf := &libcni.RuntimeConf{
		ContainerID: podID,
		NetNS:       netnsPath,
		IfName:      "eth0",
		Args: [][2]string{
			{"K8S_POD_NAME", podName},
			{"K8S_POD_NAMESPACE", podNamespace},
		},
	}

	// Add the network
	// Note: AddNetworkList returns types.Result, which might vary by version.
	res, err := nm.cniConfig.AddNetworkList(ctx, confList, rtConf)
	if err != nil {
		return nil, fmt.Errorf("failed to add network: %v", err)
	}

	return &res, nil
}

// TearDownPodNetwork removes networking for a Pod.
func (nm *NetworkManager) TearDownPodNetwork(ctx context.Context, podName, podNamespace, podID, netnsPath string) error {
    confList, err := nm.loadNetConf()
	if err != nil {
		return err
	}

	rtConf := &libcni.RuntimeConf{
		ContainerID: podID,
		NetNS:       netnsPath,
		IfName:      "eth0",
		Args: [][2]string{
			{"K8S_POD_NAME", podName},
			{"K8S_POD_NAMESPACE", podNamespace},
		},
	}

    return nm.cniConfig.DelNetworkList(ctx, confList, rtConf)
}
