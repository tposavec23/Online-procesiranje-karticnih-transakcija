package hr.foi.air.sevenpay.ui.catalogue.cart

import hr.foi.air.sevenpay.core.model.Cart

sealed interface CartUiState {
    data object Loading : CartUiState
    data class Success(val cart: Cart) : CartUiState
    data class Error(val message: String) : CartUiState
}