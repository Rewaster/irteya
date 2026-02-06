// Package port re-exports domain port interfaces for backward compatibility.
// New code should use domain.UserRepository, domain.OrderRepository, etc. directly.
package port

import "irteya/internal/domain"

// UserRepository is the port for user persistence. Prefer domain.UserRepository.
type UserRepository = domain.UserRepository

// ProductRepository is the port for product persistence. Prefer domain.ProductRepository.
type ProductRepository = domain.ProductRepository

// OrderRepository is the port for order persistence. Prefer domain.OrderRepository.
type OrderRepository = domain.OrderRepository
