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
        _state.value = EditUserUiState(user = user, selectedRole = user.role)
    }

    fun onRoleChange(role: Role) =
        _state.update { it.copy(selectedRole = role, error = null) }

    fun save() {
        val current = _state.value
        val user = current.user ?: return
        if (current.isSaving || !current.hasChanges) return

        viewModelScope.launch {
            _state.update { it.copy(isSaving = true, error = null) }
            try {
                accountRepository.updateRole(user.id, current.selectedRole)
                _state.update { it.copy(isSaving = false, isSaved = true) }
            } catch (e: CancellationException) {
                throw e
            } catch (e: OwnRoleChangeException) {
                showError("Ne možete promijeniti vlastitu ulogu.")
            } catch (e: UserNotFoundException) {
                showError("Korisnik više ne postoji.")
            } catch (e: RoleChangeForbiddenException) {
                showError("Nemate ovlasti za promjenu uloge.")
            } catch (e: Exception) {
                showError("Uloga nije promijenjena. Provjerite vezu i pokušajte ponovno.")
            }
        }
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