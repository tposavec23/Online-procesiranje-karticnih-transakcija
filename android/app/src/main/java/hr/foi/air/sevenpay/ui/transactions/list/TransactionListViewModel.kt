package hr.foi.air.sevenpay.ui.transactions.list

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.core.data.TransactionRepository
import hr.foi.air.sevenpay.core.model.Transaction
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.time.OffsetDateTime
import java.time.ZoneId

class TransactionListViewModel(
    private val transactionRepository: TransactionRepository,
    private val zone: ZoneId = ZoneId.systemDefault()
) : ViewModel() {

    private val _state = MutableStateFlow<TransactionListUiState>(TransactionListUiState.Loading)
    val state: StateFlow<TransactionListUiState> = _state.asStateFlow()

    private var loadJob: Job? = null

    fun load() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            _state.value = TransactionListUiState.Loading
            _state.value = try {
                val transactions = transactionRepository.transactions()
                if (transactions.isEmpty()) {
                    TransactionListUiState.Empty
                } else {
                    TransactionListUiState.Success(groupByDay(transactions))
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                TransactionListUiState.Error("Dohvat transakcija nije uspio. Provjerite vezu i pokušajte ponovno.")
            }
        }
    }

    // Keeps the order of the server, so the days and the transactions in them stay newest first.
    private fun groupByDay(transactions: List<Transaction>): List<TransactionDay> =
        transactions
            .map { it to OffsetDateTime.parse(it.createdAt).atZoneSameInstant(zone) }
            .groupBy { (_, createdAt) -> createdAt.toLocalDate() }
            .map { (date, entries) ->
                TransactionDay(
                    date = date,
                    transactions = entries.map { (transaction, createdAt) ->
                        TransactionRow(transaction, createdAt.toLocalTime())
                    }
                )
            }

    companion object {
        val Factory: ViewModelProvider.Factory = viewModelFactory {
            initializer {
                val application = this[APPLICATION_KEY] as SevenPayApplication
                TransactionListViewModel(application.container.transactionRepository)
            }
        }
    }
}