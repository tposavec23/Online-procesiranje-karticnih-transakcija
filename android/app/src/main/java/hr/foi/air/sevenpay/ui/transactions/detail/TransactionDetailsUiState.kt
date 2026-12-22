package hr.foi.air.sevenpay.ui.transactions.detail

import hr.foi.air.sevenpay.core.model.Transaction
import java.time.LocalDateTime

sealed interface TransactionDetailsUiState {
    data object Loading : TransactionDetailsUiState

    // The times are in the device's time zone.
    data class Success(
        val transaction: Transaction,
        val createdAt: LocalDateTime,
        val updatedAt: LocalDateTime
    ) : TransactionDetailsUiState

    data class Error(val message: String) : TransactionDetailsUiState
}