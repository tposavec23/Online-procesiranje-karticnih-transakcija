package hr.foi.air.sevenpay.ui.payment

import hr.foi.air.sevenpay.core.model.Transaction

sealed interface PaymentUiState {
    data class Form(val errorMessage: String?) : PaymentUiState

    data class Processing(val cardLast4: String) : PaymentUiState

    data class Approved(val transaction: Transaction, val cartCleared: Boolean) : PaymentUiState

    data class Declined(val transaction: Transaction) : PaymentUiState

    data class BankUnavailable(val transaction: Transaction) : PaymentUiState

    // The card does not belong to any supported bank. No bank was asked, so the customer was not charged.
    data class UnknownBank(val transaction: Transaction) : PaymentUiState

    // The bank did not confirm the charge, or the answer did not arrive, so the customer may have been charged.
    data class Unknown(val cardLast4: String) : PaymentUiState
}