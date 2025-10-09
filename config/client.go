package config

import (
	"fmt"
	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"gorm.io/driver/mysql"

	"github.com/pkg/errors"
	"gorm.io/gorm"
)

func initRDBClient() (*gorm.DB, error) {
	rdbUser := os.Getenv("RDB_USER")
	rdbPassword := os.Getenv("RDB_PASSWORD")
	rdbHost := os.Getenv("RDB_HOST")
	rdbPort := os.Getenv("RDB_PORT")
	rdbDBName := os.Getenv("RDB_DBNAME")
	rdbSSLMode := os.Getenv("RDB_SSLMODE")
	if rdbUser == "" || rdbPassword == "" || rdbHost == "" || rdbPort == "" || rdbSSLMode == "" || rdbDBName == "" {
		return nil, errors.New("missing RDB env")
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		rdbUser, rdbPassword, rdbHost, rdbPort, rdbDBName)
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN: dsn,
	}), &gorm.Config{})
	if err != nil {
		return nil, errors.Wrap(err, "failed to connet specified db")
	}
	//db.Logger = logger.Discard.LogMode(logger.Silent)
	return db, nil
}

func initK8sClient(kubeconfigFile string) (*kubernetes.Clientset, error) {
	var config *rest.Config
	_, err := os.Stat(kubeconfigFile)
	if err != nil {
		config, err = rest.InClusterConfig()
	} else {
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfigFile)
	}
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(config)
}
