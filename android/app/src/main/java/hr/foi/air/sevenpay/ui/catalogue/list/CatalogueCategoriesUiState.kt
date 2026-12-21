package hr.foi.air.sevenpay.ui.catalogue.list

import hr.foi.air.sevenpay.core.model.Category

sealed interface CatalogueCategoriesUiState {
    data object Loading : CatalogueCategoriesUiState

    data class Success(
        val categories: List<Category>
    ) : CatalogueCategoriesUiState

    data class Error(
        val message: String
    ) : CatalogueCategoriesUiState
}