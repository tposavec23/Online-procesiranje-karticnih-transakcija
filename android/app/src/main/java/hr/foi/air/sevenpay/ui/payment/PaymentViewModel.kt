package hr.foi.air.sevenpay.ui.payment

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.ViewModelProvider.AndroidViewModelFactory.Companion.APPLICATION_KEY
import androidx.lifecycle.createSavedStateHandle
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import hr.foi.air.sevenpay.SevenPayApplication
import hr.foi.air.sevenpay.cardinput.CardInput
import hr.foi.air.sevenpay.core.data.CartRepository
import hr.foi.air.sevenpay.core.data.TransactionRepository
import hr.foi.air.sevenpay.core.exception.InvalidChargeException
import hr.foi.air.sevenpay.core.model.Card
import hr.foi.air.sevenpay.core.model.Cart
import hr.foi.air.sevenpay.core.model.DeclineReason
import hr.foi.air.sevenpay.core.model.TransactionStatus
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.util.UUID

private const val IDEMPOTENCY_KEY = "idempotencyKey"
private const val UNFINISHED_CHARGE =
    "Prethodna naplata nije završena. Naplati istom karticom, kupac neće biti terećen dvaput."

class PaymentViewModel(
    val cardInputs: List<CardInput>,
    cart: Cart,
    private val transactionRepository: TransactionRepository,
    private val cartRepository: CartRepository,
    private val savedStateHandle: SavedStateHandle
) : ViewModel() {

    val total: Long = cart.totalPrice
    private val items = cart.items

    // Saved, so a charge with an unknown outcome keeps its key after process death. Never the card.
    private var idempotencyKey: String?
        get() = savedStateHandle[IDEMPOTENCY_KEY]
        set(value) {
            savedStateHandle[IDEMPOTENCY_KEY] = value
        }

    // A saved key means the process was recreated during this payment, and its outcome may be unknown.
    private val _state = MutableStateFlow<PaymentUiState>(
        PaymentUiState.Form(errorMessage = if (idempotencyKey != null) UNFINISHED_CHARGE else null)
    )
    val state: StateFlow<PaymentUiState> = _state.asStateFlow()

    // Kept in memory only, for "Pokušaj ponovno" after an unknown outcome or an unavailable bank.
    private var retryCard: Card? = null

    fun pay(card: Card) {
        if (_state.value !is PaymentUiState.Form) return

        send(currentOrNewKey(), card)
    }

    // After an unknown outcome the key is kept, so the bank cannot charge twice. An unavailable bank is a final answer
    // whose key is gone, so the same card is sent again with a new one.
    fun retry() {
        val card = retryCard
        val state = _state.value
        val isRetryable = state is PaymentUiState.Unknown || state is PaymentUiState.BankUnavailable
        if (card == null || !isRetryable) return

        send(currentOrNewKey(), card)
    }

    fun tryAnotherCard() {
        val state = _state.value
        if (state is PaymentUiState.Declined || state is PaymentUiState.UnknownBank) {
            _state.value = PaymentUiState.Form(errorMessage = null)
        }
    }

    fun leave() {
        retryCard = null
    }

    private fun currentOrNewKey(): String =
        idempotencyKey ?: UUID.randomUUID().toString().also { idempotencyKey = it }

    private fun send(key: String, card: Card) {
        val cardLast4 = card.number.takeLast(4)
        retryCard = card
        // Set before the coroutine starts, so a second tap finds Processing and sends nothing.
        _state.value = PaymentUiState.Processing(cardLast4)

        viewModelScope.launch {
            _state.value = try {
                val transaction = transactionRepository.charge(key, card, items)
                when (transaction.status) {
                    TransactionStatus.APPROVED -> {
                        // The key stays: if the process dies before the cart is emptied, paying again in this
                        // payment returns this approved transaction instead of charging again.
                        retryCard = null
                        PaymentUiState.Approved(transaction, cartCleared = clearCart())
                    }
                    TransactionStatus.DECLINED if transaction.declineReason == DeclineReason.BANK_UNAVAILABLE -> {
                        // A final answer, so the next attempt gets a new key; the card stays for "Pokušaj ponovno".
                        idempotencyKey = null
                        PaymentUiState.BankUnavailable(transaction)
                    }
                    TransactionStatus.DECLINED if transaction.declineReason == DeclineReason.UNKNOWN_BANK -> {
                        // A final answer: no bank was asked and nothing was charged, so the next attempt gets a new key.
                        // The card is dropped, because sending the same card again would give the same answer.
                        idempotencyKey = null
                        retryCard = null
                        PaymentUiState.UnknownBank(transaction)
                    }
                    TransactionStatus.DECLINED -> {
                        // A final answer: nothing was charged, so the next attempt gets a new key.
                        idempotencyKey = null
                        retryCard = null
                        PaymentUiState.Declined(transaction)
                    }
                    TransactionStatus.PENDING, null -> PaymentUiState.Unknown(cardLast4)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: InvalidChargeException) {
                // Nothing was charged, so the next attempt gets a new key.
                idempotencyKey = null
                retryCard = null
                PaymentUiState.Form("Naplata nije prihvaćena. Provjeri podatke kartice i košaricu.")
            } catch (e: Exception) {
                PaymentUiState.Unknown(cardLast4)
            }
        }
    }

    // The payment is approved either way; the merchant is warned when the paid items stay in the cart.
    private suspend fun clearCart(): Boolean =
        try {
            cartRepository.clearCart()
            true
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            false
        }

    companion object {
        fun factory(cart: Cart): ViewModelProvider.Factory = viewModelFactory {
            initializer {
                val container = (this[APPLICATION_KEY] as SevenPayApplication).container
                PaymentViewModel(
                    cardInputs = container.cardInputs,
                    cart = cart,
                    transactionRepository = container.transactionRepository,
                    cartRepository = container.cartRepository,
                    savedStateHandle = createSavedStateHandle()
                )
            }
        }
    }
}
