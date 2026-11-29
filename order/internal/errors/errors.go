package errors

import (
	"errors"
)

var (
	// Ошибки заказов
	ErrOrderNotFound       = errors.New("заказ не найден")
	ErrOrderAlreadyPaid    = errors.New("заказ уже оплачен")
	ErrOrderCancelled      = errors.New("заказ отменён")
	ErrStatusOrderConflict = errors.New("конфликт статусов заказа")
	ErrOrderAssembled = errors.New("заказ уже собран")
	
	// Ошибки деталей
	ErrPartNotFound = errors.New("деталь не найдена")
	ErrOutOfStock   = errors.New("деталь отсутствует на складе")

	// Ошибки валидации
	ErrInvalidUUID = errors.New("неверный формат UUID")

)
