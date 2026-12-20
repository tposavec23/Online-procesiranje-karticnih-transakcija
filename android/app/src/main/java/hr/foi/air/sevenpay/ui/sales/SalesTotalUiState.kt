package hr.foi.air.sevenpay.ui.sales

import hr.foi.air.sevenpay.core.model.SalesTotal
import java.time.LocalDate

// Both days are included: the merchant picks whole days, the ViewModel turns them into exact times.
data class SalesTotalUiState(
    val from: LocalDate,
    val to: LocalDate,
    val result: SalesTotalResult = SalesTotalResult.Idle
)

sealed interface SalesTotalResult {
    data object Idle : SalesTotalResult
    data object Loading : SalesTotalResult
    data class Success(val total: SalesTotal) : SalesTotalResult
    data class Error(val message: String) : SalesTotalResult
}