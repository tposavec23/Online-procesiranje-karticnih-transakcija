package hr.foi.air.sevenpay.ui.transactions.list

import hr.foi.air.sevenpay.core.model.Transaction
import java.time.LocalDate
import java.time.LocalTime

sealed interface TransactionListUiState {
    data object Loading : TransactionListUiState
    data object Empty : TransactionListUiState
    data class Success(val days: List<TransactionDay>) : TransactionListUiState
    data class Error(val message: String) : TransactionListUiState
}

// The transactions of one day in the device's time zone, the newest first.
data class TransactionDay(
    val date: LocalDate,
    val transactions: List<TransactionRow>
)

data class TransactionRow(
    val transaction: Transaction,
    val time: LocalTime
)