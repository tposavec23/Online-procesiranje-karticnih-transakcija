package hr.foi.air.sevenpay.ui.admin.users

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.core.data.AccountRepository
import hr.foi.air.sevenpay.core.exception.CreateUserException
import hr.foi.air.sevenpay.core.model.Role
import hr.foi.air.sevenpay.core.network.model.CreateUserRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

class CreateUserViewModel(
    private val accountRepository: AccountRepository
) : ViewModel() {

    private val _state = MutableStateFlow(CreateUserUiState())
    val state: StateFlow<CreateUserUiState> = _state.asStateFlow()

    fun onFirstNameChange(value: String) =
        _state.update { it.copy(firstName = value, fieldErrors = it.fieldErrors - "firstName") }
    fun onLastNameChange(value: String) =
        _state.update { it.copy(lastName = value, fieldErrors = it.fieldErrors - "lastName") }
    fun onUsernameChange(value: String) =
        _state.update { it.copy(username = value, fieldErrors = it.fieldErrors - "username") }
    fun onPasswordChange(value: String) =
        _state.update { it.copy(password = value, fieldErrors = it.fieldErrors - "password") }
    fun onRoleChange(value: Role) =
        _state.update { it.copy(role = value, fieldErrors = it.fieldErrors - "role") }

    fun reset() {
        _state.value = CreateUserUiState()
    }

    fun submit() {
        val current = _state.value
        if (current.isSubmitting) return

        viewModelScope.launch {
            _state.update { it.copy(isSubmitting = true, fieldErrors = emptyMap(), generalError = null) }
            try {
                accountRepository.createUser(
                    CreateUserRequest(
                        firstName = current.firstName,
                        lastName = current.lastName,
                        username = current.username,
                        password = current.password,
                        role = current.role
                    )
                )
                _state.update { it.copy(isSubmitting = false, isCreated = true) }
            } catch (e: CancellationException) {
                throw e
            } catch (e: CreateUserException) {
                val field = e.field
                val message = CreateUserErrorMessages.forField(field, e.code)
                _state.update {
                    if (field != null) {
                        it.copy(isSubmitting = false, fieldErrors = mapOf(field to message))
                    } else {
                        it.copy(isSubmitting = false, generalError = message)
                    }
                }
            } catch (e: Exception) {
                _state.update { it.copy(isSubmitting = false, generalError = CreateUserErrorMessages.GENERAL) }
            }
        }
    }

    companion object {
        val Factory: ViewModelProvider.Factory = viewModelFactory {
            initializer {
                val application = this[APPLICATION_KEY] as SevenPayApplication
                CreateUserViewModel(application.container.accountRepository)
            }
        }
    }
}