package hr.foi.air.sevenpay.ui.payment

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import hr.foi.air.sevenpay.cardinput.CardInput
import hr.foi.air.sevenpay.core.model.Card
import hr.foi.air.sevenpay.core.model.Cart

@Composable
fun PaymentRoute(
    checkoutId: String,
    cart: Cart,
    onBack: () -> Unit,
    onNewSale: () -> Unit,
    modifier: Modifier = Modifier
) {
    val viewModel: PaymentViewModel = viewModel(
        key = "payment-$checkoutId",
        factory = PaymentViewModel.factory(cart)
    )
    val state by viewModel.state.collectAsStateWithLifecycle()
    val leave = {
        viewModel.leave()
        onBack()
    }

    // Always enabled: while the charge is processed back does nothing, so the payment cannot be left half way.
    BackHandler {
        if (state !is PaymentUiState.Processing) leave()
    }

    when (val current = state) {
        is PaymentUiState.Form -> PaymentForm(
            total = viewModel.total,
            cardInputs = viewModel.cardInputs,
            errorMessage = current.errorMessage,
            onPay = viewModel::pay,
            onBack = leave,
            modifier = modifier
        )

        is PaymentUiState.Processing -> PaymentProcessing(
            total = viewModel.total,
            cardLast4 = current.cardLast4,
            modifier = modifier
        )

        is PaymentUiState.Approved -> PaymentApproved(
            transaction = current.transaction,
            cartCleared = current.cartCleared,
            onNewSale = onNewSale,
            modifier = modifier
        )

        is PaymentUiState.Declined -> PaymentDeclined(
            transaction = current.transaction,
            onTryAnotherCard = viewModel::tryAnotherCard,
            onBack = leave,
            modifier = modifier
        )

        is PaymentUiState.BankUnavailable -> PaymentBankUnavailable(
            transaction = current.transaction,
            onRetry = viewModel::retry,
            onBack = leave,
            modifier = modifier
        )

        is PaymentUiState.UnknownBank -> PaymentUnknownBank(
            transaction = current.transaction,
            onTryAnotherCard = viewModel::tryAnotherCard,
            onBack = leave,
            modifier = modifier
        )

        is PaymentUiState.Unknown -> PaymentUnknown(
            total = viewModel.total,
            cardLast4 = current.cardLast4,
            onRetry = viewModel::retry,
            onCancel = leave,
            modifier = modifier
        )
    }
}

// The entered card lives only here, with the input's fields: both are gone once the form leaves the screen.
@Composable
private fun PaymentForm(
    total: Long,
    cardInputs: List<CardInput>,
    errorMessage: String?,
    onPay: (Card) -> Unit,
    onBack: () -> Unit,
    modifier: Modifier
) {
    // Only the name of the chosen input is saved, never the card.
    var selectedName by rememberSaveable { mutableStateOf<String?>(null) }
    var card by remember { mutableStateOf<Card?>(null) }
    val inputNames = remember(cardInputs) { cardInputs.map { it.name } }
    val selected = cardInputs.find { it.name == selectedName } ?: cardInputs.firstOrNull()

    PaymentScreen(
        total = total,
        inputNames = inputNames,
        selectedName = selected?.name,
        onSelectInput = { name ->
            if (name != selected?.name) {
                selectedName = name
                card = null
            }
        },
        canPay = card != null,
        errorMessage = errorMessage,
        onPay = { card?.let(onPay) },
        onBack = onBack,
        modifier = modifier
    ) {
        selected?.let { input ->
            key(input.name) {
                input.Content(modifier = Modifier.fillMaxWidth(), onCardChange = { card = it })
            }
        }
    }
}
