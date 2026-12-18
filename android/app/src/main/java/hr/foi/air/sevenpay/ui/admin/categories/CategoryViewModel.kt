package hr.foi.air.sevenpay.ui.admin.categories

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.core.data.CategoryRepository
import hr.foi.air.sevenpay.core.exception.CategoryInUseException
import hr.foi.air.sevenpay.core.exception.CategoryNameTakenException
import hr.foi.air.sevenpay.core.exception.CategoryValidationException
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.launch

class CategoryViewModel(
    private val repository: CategoryRepository
) : ViewModel() {

    companion object {
        val Factory = viewModelFactory {
            initializer {
                val application = this[APPLICATION_KEY] as SevenPayApplication
                CategoryViewModel(application.container.categoryRepository)
            }
        }
    }

    private val _uiState =
        MutableStateFlow<CategoryUiState>(CategoryUiState.Loading)
    val uiState: StateFlow<CategoryUiState> = _uiState.asStateFlow()

    private val _isCreating = MutableStateFlow(false)
    val isCreating: StateFlow<Boolean> = _isCreating.asStateFlow()

    private val _isUpdating = MutableStateFlow(false)
    val isUpdating: StateFlow<Boolean> = _isUpdating.asStateFlow()

    private val _updateError = MutableStateFlow<String?>(null)
    val updateError: StateFlow<String?> = _updateError.asStateFlow()

    private val _isDeleting = MutableStateFlow(false)
    val isDeleting: StateFlow<Boolean> = _isDeleting.asStateFlow()

    private val _deleteError = MutableStateFlow<String?>(null)
    val deleteError: StateFlow<String?> = _deleteError.asStateFlow()

    private val _messages = Channel<String>(Channel.BUFFERED)
    val messages = _messages.receiveAsFlow()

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

                _messages.send("Kategorija je uspješno dodana.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: CategoryNameTakenException) {
                _messages.send(
                    "Kategorija s tim nazivom već postoji."
                )
            } catch (e: CategoryValidationException) {
                _messages.send(validationMessage(e))
            } catch (e: Exception) {
                _messages.send(
                    "Dodavanje kategorije nije uspjelo."
                )
            } finally {
                _isCreating.value = false
            }
        }
    }

    fun updateCategory(
        id: Int,
        name: String,
        description: String,
        onSuccess: () -> Unit
    ) {
        val trimmedName = name.trim()
        val trimmedDescription = description.trim()

        if (trimmedName.isBlank() || _isUpdating.value) return

        _isUpdating.value = true
        _updateError.value = null

        viewModelScope.launch {
            try {
                repository.updateCategory(
                    id,
                    trimmedName,
                    trimmedDescription
                )

                onSuccess()
                loadCategories()

                _messages.send("Promjene kategorije su spremljene.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: CategoryNameTakenException) {
                _updateError.value =
                    "Kategorija s tim nazivom već postoji."
            } catch (e: CategoryValidationException) {
                _updateError.value = validationMessage(e)
            } catch (e: Exception) {
                _updateError.value =
                    "Uređivanje kategorije nije uspjelo."
            } finally {
                _isUpdating.value = false
            }
        }
    }

    fun clearUpdateError() {
        _updateError.value = null
    }

    fun deleteCategory(
        id: Int,
        onSuccess: () -> Unit
    ) {
        if (_isDeleting.value ||
            _isCreating.value ||
            _isUpdating.value
        ) return

        _isDeleting.value = true
        _deleteError.value = null

        viewModelScope.launch {
            try {
                repository.deleteCategory(id)

                onSuccess()
                loadCategories()

                _messages.send("Kategorija je uspješno obrisana.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: CategoryInUseException) {
                _deleteError.value =
                    "Kategoriju nije moguće obrisati jer su joj " +
                            "pridruženi artikli."
            } catch (e: Exception) {
                _deleteError.value =
                    "Brisanje kategorije nije uspjelo."
            } finally {
                _isDeleting.value = false
            }
        }
    }

    fun clearDeleteError() {
        _deleteError.value = null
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

    private fun validationMessage(
        exception: CategoryValidationException
    ): String {
        return when (exception.field) {
            "name" -> when (exception.code) {
                "required" ->
                    "Naziv kategorije je obavezan."

                "too_long" ->
                    "Naziv kategorije može sadržavati najviše 100 znakova."

                else ->
                    "Naziv kategorije nije ispravan."
            }

            "description" -> when (exception.code) {
                "too_long" ->
                    "Opis kategorije može sadržavati najviše 500 znakova."

                else ->
                    "Opis kategorije nije ispravan."
            }

            else -> "Provjerite unesene podatke."
        }
    }
}