// Package repository groups the data-access adapters.
package repository

//go:generate mockgen -source=sql/querier.go -destination=mocks/querier.go -package=mocks
