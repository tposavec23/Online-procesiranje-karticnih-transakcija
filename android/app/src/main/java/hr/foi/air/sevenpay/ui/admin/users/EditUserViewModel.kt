package hr.foi.air.sevenpay.ui.admin.users

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.core.data.AccountRepository
import hr.foi.air.sevenpay.core.exception.OwnRoleChangeException
import hr.foi.air.sevenpay.core.exception.RoleChangeForbiddenException
import hr.foi.air.sevenpay.core.exception.UpdateUserException
import hr.foi.air.sevenpay.core.exception.UserNotFoundException
import hr.foi.air.sevenpay.core.model.Role
import hr.foi.air.sevenpay.core.model.User
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

class EditUserViewModel(
    private val accountRepository: AccountRepository
) : ViewModel() {

    private val _state = MutableStateFlow(EditUserUiState())
    val state: StateFlow<EditUserUiState> = _state.asStateFlow()

    fun open(user: User) {
        _state.value = EditUserUiState(
            user = user,
            firstName = user.firstName,
            lastName = user.lastName,
            username = user.username,
            selectedRole = user.role
        )
    }

    fun onRoleChange(role: Role) =
        _state.update { it.copy(selectedRole = role, error = null) }

    fun onFirstNameChange(value: String) =
        _state.update { it.copy(firstName = value, fieldErrors = it.fieldErrors - "firstName", error = null) }

    fun onLastNameChange(value: String) =
        _state.update { it.copy(lastName = value, fieldErrors = it.fieldErrors - "lastName", error = null) }

    fun onUsernameChange(value: String) =
        _state.update { it.copy(username = value, fieldErrors = it.fieldErrors - "username", error = null) }

    fun onPasswordChange(value: String) =
        _state.update { it.copy(newPassword = value, fieldErrors = it.fieldErrors - "password", error = null) }

    fun save() {
        val current = _state.value
        val user = current.user ?: return
        if (current.isSaving || !current.hasChanges) return

        val errors = validate(current)
        if (errors.isNotEmpty()) {
            _state.update { it.copy(fieldErrors = errors) }
            return
        }

        viewModelScope.launch {
            _state.update { it.copy(isSaving = true, error = null, fieldErrors = emptyMap()) }
            try {
                if (current.hasDataChanges) {
                    accountRepository.updateUser(
                        id = user.id,
                        firstName = current.firstName.trim(),
                        lastName = current.lastName.trim(),
                        username = current.username.trim(),
                        newPassword = current.newPassword.ifEmpty { null }
                    )
                }
                if (current.hasRoleChange) {
                    accountRepository.updateRole(user.id, current.selectedRole)
                }
                _state.update { it.copy(isSaving = false, isSaved = true) }
            } catch (e: CancellationException) {
                throw e
            } catch (e: UpdateUserException) {
                val field = e.field
                val message = CreateUserErrorMessages.forField(field, e.code)
                if (field != null) {
                    _state.update { it.copy(isSaving = false, fieldErrors = mapOf(field to message)) }
                } else {
                    showError(message)
                }
            } catch (e: OwnRoleChangeException) {
                showError("Ne možete promijeniti vlastitu ulogu.")
            } catch (e: UserNotFoundException) {
                showError("Korisnik više ne postoji.")
            } catch (e: RoleChangeForbiddenException) {
                showError("Nemate ovlasti za promjenu uloge.")
            } catch (e: Exception) {
                showError("Promjene nisu spremljene. Provjerite vezu i pokušajte ponovno.")
            }
        }
    }

    private fun validate(state: EditUserUiState): Map<String, String> {
        val errors = mutableMapOf<String, String>()
        listOf(
            "firstName" to state.firstName,
            "lastName" to state.lastName,
            "username" to state.username
        ).forEach { (field, value) ->
            val trimmed = value.trim()
            when {
                trimmed.isEmpty() -> errors[field] = CreateUserErrorMessages.forField(field, "required")
                trimmed.length > 50 -> errors[field] = CreateUserErrorMessages.forField(field, "too_long")
            }
        }
        val password = state.newPassword
        if (password.isNotEmpty()) {
            when {
                password.length < 8 -> errors["password"] = CreateUserErrorMessages.forField("password", "too_short")
                password.toByteArray().size > 72 -> errors["password"] = CreateUserErrorMessages.forField("password", "too_long")
            }
        }
        return errors
    }

    private fun showError(message: String) =
        _state.update { it.copy(isSaving = false, error = message) }

    companion object {
        val Factory: ViewModelProvider.Factory = viewModelFactory {
            initializer {
                val application = this[APPLICATION_KEY] as SevenPayApplication
                EditUserViewModel(application.container.accountRepository)
            }
        }
    }
}