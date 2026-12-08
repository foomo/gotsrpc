package parser

import "github.com/foomo/gotsrpc/v3/config"

func ParsePackage(gomod config.Namespace, packageName string) (any, error) {
	return parsePackage(nil, gomod, packageName)
}

func IsLoaded(gomod config.Namespace, packageName string) bool {
	_, ok := loadedPackages[gomod.Path+"\x00"+packageName]

	return ok
}
