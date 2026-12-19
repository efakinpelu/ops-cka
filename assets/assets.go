package assets

import (
	"embed"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
)

var (
	//go:embed manifests/*
	manifests  embed.FS
	appsScheme = runtime.NewScheme()
	appsCode   = serializer.NewCodecFactory(appsScheme)
)

func init() {
	if err := appsv1.AddToScheme(appsScheme); err != nil {
		panic(err)
	}
}

func GetDeploymentFromFile(name string) *appsv1.Deployment {
	deploymentBytes, err := manifests.ReadFile(name)
	// debug file not found panic
	entries, _ := manifests.ReadDir(name)
	for _, e := range entries {
		fmt.Println("Found Embeded: ", e.Name(), "isDir", e.IsDir())
	}
	if err != nil {
		panic(err)
	}
	deploymentObject, err := runtime.Decode(
		appsCode.UniversalDecoder(appsv1.SchemeGroupVersion),
		deploymentBytes,
	)
	if err != nil {
		panic(err)
	}
	return deploymentObject.(*appsv1.Deployment)
}
