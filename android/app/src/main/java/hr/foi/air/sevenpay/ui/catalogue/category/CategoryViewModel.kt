package hr.foi.air.sevenpay.ui.catalogue.category

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import hr.foi.air.sevenpay.core.data.CategoryRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class CategoryViewModel(
    private val repository: CategoryRepository
) : ViewModel() {

    private val _uiState =
        MutableStateFlow<CategoryUiState>(CategoryUiState.Loading)

    private val _isCreating = MutableStateFlow(false)
    val isCreating: StateFlow<Boolean> = _isCreating.asStateFlow()

    val uiState: StateFlow<CategoryUiState> =
        _uiState.asStateFlow()

    init {
        loadCategories()
    }

    fun createCategory(
        name: String,
        onSuccess: () -> Unit
    ) {
        val trimmedName = name.trim()

        if (trimmedName.isBlank() || _isCreating.value) return

        _isCreating.value = true

        viewModelScope.launch {
            try {
                repository.createCategory(trimmedName, "")
                onSuccess()
                loadCategories()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value = CategoryUiState.Error(
                    "Dodavanje kategorije nazalost nije uspjelo."
                )
            } finally {
                _isCreating.value = false
            }
        }
    }
    fun loadCategories() {
        viewModelScope.launch {
            _uiState.value = CategoryUiState.Loading

            try {
                val categories = repository.getCategories()

                _uiState.value = CategoryUiState.Success(categories)

            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _uiState.value = CategoryUiState.Error(
                    "Dohvat kategorija nije uspio."
                )
            }
        }
    }
}