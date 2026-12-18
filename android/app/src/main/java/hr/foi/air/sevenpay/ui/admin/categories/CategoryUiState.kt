package hr.foi.air.sevenpay.ui.admin.categories

import hr.foi.air.sevenpay.core.model.Category

sealed interface CategoryUiState {

    data object Loading : CategoryUiState

    data class Success(
        val categories: List<Category>
    ) : CategoryUiState

    data class Error(
        val message: String
    ) : CategoryUiState
}