package config

import (
	"os"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"k8s.io/client-go/kubernetes"
)

var (
	Cfg         *Config
	RDB         *gorm.DB
	K8sCli      *kubernetes.Clientset
	MyPodNs     string
	SensitiveNS []string
)

type Config struct {
	RunMode           string `mapstructure:"runMode"` // dev or prod
	LogMode           string `mapstructure:"logMode"` // file or ""
	DatabaseAddress   string `mapstructure:"databaseAddress"`
	PrometheusAddress string `mapstructure:"prometheusAddress"`
	KubeConfigPath    string `mapstructure:"kubeConfigPath"`
}

func InitConfig(configName string) error {
	MyPodNs = os.Getenv("MY_POD_NAMESPACE")
	SensitiveNS = []string{"kube-system", MyPodNs}

	Cfg = &Config{}
	viper.AutomaticEnv()
	viper.AddConfigPath("config")
	viper.SetConfigName(configName)
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig()
	if err != nil {
		return errors.Wrap(err, "failed to read config")
	}
	err = viper.Unmarshal(Cfg)
	if err != nil {
		return errors.Wrap(err, "unable to decode into struct")
	}

	logrus.SetFormatter(&LogFormatter{})
	logrus.SetReportCaller(true)
	if Cfg.RunMode == "dev" {
		logrus.SetLevel(logrus.DebugLevel)
	}

	if Cfg.LogMode == "file" {
		w, err := initLogFile()
		if err != nil {
			return errors.Wrap(err, "failed to init logfile")
		}
		logrus.SetOutput(w)
	}

	K8sCli, err = initK8sClient(Cfg.KubeConfigPath)
	if err != nil {
		return errors.Wrap(err, "failed to init k8s config")
	}

	logrus.Infoln("finished init application ")
	return nil
}
