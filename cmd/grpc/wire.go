//go:build wireinject
// +build wireinject

package main

import "github.com/google/wire"

func InitializeApp() (*App, func(), error) {
	panic(wire.Build(ProviderSet))
}
