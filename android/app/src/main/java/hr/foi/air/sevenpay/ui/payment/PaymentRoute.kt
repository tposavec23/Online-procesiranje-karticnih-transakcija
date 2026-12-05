package hr.foi.air.sevenpay.ui.payment

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.lifecycle.viewmodel.compose.viewModel
import hr.foi.air.sevenpay.core.model.Card

@Composable
fun PaymentRoute(
    total: Long,
    onPay: (Card) -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier
) {
    val viewModel: PaymentViewModel = viewModel(factory = PaymentViewModel.Factory)
    val cardInputs = viewModel.cardInputs
    // Only the chosen input's name is saved, never the card.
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
