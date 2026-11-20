package v1

import (
	"errors"
	"net/http"
	"slices"

	"github.com/0sokrat0/marketplace/internal/entity"
)

const (
	_invalidBody    = "Неверные данные запроса"
	_internalServer = "Внутренняя ошибка сервера"
)

type apiError struct {
	target error
	code   int
	msg    string
}

func errorResponse(w http.ResponseWriter, code int, msg string) {
	http.Error(w, msg, code)
}

func (r *V1) fail(w http.ResponseWriter, err error, where string) {
	r.l.Error(err, where)

	for _, e := range r.errs {
		if errors.Is(err, e.target) {
			errorResponse(w, e.code, e.msg)

			return
		}
	}

	errorResponse(w, http.StatusInternalServerError, _internalServer)
}

func newErrors() []apiError {
	return slices.Concat(userErrors(), catalogErrors(), productErrors(), cartErrors(), orderErrors())
}

func userErrors() []apiError {
	return []apiError{
		{entity.ErrInvalidCredentials, http.StatusUnauthorized, "Неверный логин или пароль"},
		{entity.ErrInvalidLogin, http.StatusBadRequest, "Логин от 3 до 32 символов: буквы, цифры и подчеркивание"},
		{entity.ErrShortPassword, http.StatusBadRequest, "Пароль должен быть не короче 6 символов"},
		{entity.ErrPasswordsDiffer, http.StatusBadRequest, "Пароли не совпадают"},
	}
}

func catalogErrors() []apiError {
	return []apiError{
		{entity.ErrCategoryNotFound, http.StatusNotFound, "Категория не найдена"},
		{entity.ErrCategoryExists, http.StatusConflict, "Категория с таким названием уже есть"},
		{entity.ErrPickupPointNotFound, http.StatusNotFound, "Пункт выдачи не найден"},
		{entity.ErrPickupPointUsed, http.StatusConflict, "Пункт выдачи используется в заказах, удалить его нельзя"},
		{entity.ErrInvalidName, http.StatusBadRequest, "Название обязательно и не длиннее 200 символов"},
		{entity.ErrInvalidAddress, http.StatusBadRequest, "Адрес обязателен и не длиннее 300 символов"},
	}
}

func productErrors() []apiError {
	return []apiError{
		{entity.ErrProductNotFound, http.StatusNotFound, "Товар не найден"},
		{entity.ErrInvalidProduct, http.StatusBadRequest, "Неверные данные товара или категории"},
		{entity.ErrProductUnavailable, http.StatusBadRequest, "Товар недоступен для покупки"},
		{entity.ErrNotEnoughStock, http.StatusBadRequest, "Товара на складе недостаточно"},
		{entity.ErrReviewNotFound, http.StatusNotFound, "Отзыв не найден"},
		{entity.ErrInvalidRating, http.StatusBadRequest, "Оценка от 1 до 5"},
		{entity.ErrReviewTooLong, http.StatusBadRequest, "Отзыв не длиннее 1000 символов"},
	}
}

func cartErrors() []apiError {
	return []apiError{
		{entity.ErrInvalidQuantity, http.StatusBadRequest, "Количество должно быть больше нуля"},
		{entity.ErrNotInCart, http.StatusNotFound, "Товара нет в корзине"},
		{entity.ErrNotInFavorites, http.StatusNotFound, "Товара нет в избранном"},
		{entity.ErrEmptyCart, http.StatusBadRequest, "Корзина пуста"},
	}
}

func orderErrors() []apiError {
	return []apiError{
		{entity.ErrOrderNotFound, http.StatusNotFound, "Заказ не найден"},
		{entity.ErrOrderCancelled, http.StatusBadRequest, "Статус отмененного заказа изменить нельзя"},
		{entity.ErrInvalidStatus, http.StatusBadRequest, "Неизвестный статус заказа"},
		{entity.ErrInvalidDeliveryMethod, http.StatusBadRequest, "Выберите способ получения: доставка или самовывоз"},
		{entity.ErrDeliveryThreshold, http.StatusBadRequest, "Доставка по адресу доступна для заказов от 600 ₽, выберите самовывоз"},
		{entity.ErrInvalidDelivery, http.StatusBadRequest, "Укажите адрес доставки, от 5 до 200 символов"},
		{entity.ErrPickupPointRequired, http.StatusBadRequest, "Выберите пункт выдачи из списка"},
	}
}
