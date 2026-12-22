package hr.foi.air.sevenpay.ui.transactions.detail

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.core.data.TransactionRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.time.LocalDateTime
import java.time.OffsetDateTime
import java.time.ZoneId

class TransactionDetailsViewModel(
    private val transactionRepository: TransactionRepository,
    private val zone: ZoneId = ZoneId.systemDefault()
) : ViewModel() {

    private val _state = MutableStateFlow<TransactionDetailsUiState>(TransactionDetailsUiState.Loading)
    val state: StateFlow<TransactionDetailsUiState> = _state.asStateFlow()

    // The request for the previous transaction, cancelled when another one is opened.
    private var loadJob: Job? = null

    fun load(id: String) {
        loadJob?.cancel()
        _state.value = TransactionDetailsUiState.Loading
        loadJob = viewModelScope.launch {
            _state.value = try {
                val transaction = transactionRepository.transaction(id)
                TransactionDetailsUiState.Success(
                    transaction = transaction,
                    createdAt = toLocal(transaction.createdAt),
                    updatedAt = toLocal(transaction.updatedAt)
                )
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                TransactionDetailsUiState.Error("Dohvat detalja nije uspio. Provjerite vezu i pokušajte ponovno.")
            }
        }
    }

    private fun toLocal(time: String): LocalDateTime =
        OffsetDateTime.parse(time).atZoneSameInstant(zone).toLocalDateTime()

    companion object {
        val Factory: ViewModelProvider.Factory = viewModelFactory {
            initializer {
                val application = this[APPLICATION_KEY] as SevenPayApplication
                TransactionDetailsViewModel(application.container.transactionRepository)
            }
        }
    }
}