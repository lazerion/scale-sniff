package discovery

import (
	"go.uber.org/fx"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func ProvideKubernetesClient() (kubernetes.Interface, error) {
	config, err := clientcmd.NewDefaultClientConfigLoadingRules().Load()
	if err != nil {
		return nil, err
	}
	restConfig, err := clientcmd.NewDefaultClientConfig(*config, &clientcmd.ConfigOverrides{}).ClientConfig()
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(restConfig)
}

var Module = fx.Module("k8s",
	fx.Provide(ProvideKubernetesClient),
	fx.Provide(NewHPADiscovery),
	fx.Provide(NewServiceDiscovery),
	fx.Provide(NewWorkloadDiscovery),
)
