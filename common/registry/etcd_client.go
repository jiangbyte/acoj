package registry

import (
	"go.etcd.io/etcd/client/pkg/v3/transport"
	clientv3 "go.etcd.io/etcd/client/v3"
	"os"
)

func newEtcdClient(cfg clientv3.Config) (*clientv3.Client, error) {
	if ca := os.Getenv("ACOJ_ETCD_CA"); ca != "" {
		info := transport.TLSInfo{TrustedCAFile: ca, CertFile: os.Getenv("ACOJ_ETCD_CERT"), KeyFile: os.Getenv("ACOJ_ETCD_KEY")}
		tlsConfig, err := info.ClientConfig()
		if err != nil {
			return nil, err
		}
		cfg.TLS = tlsConfig
	}
	return clientv3.New(cfg)
}
