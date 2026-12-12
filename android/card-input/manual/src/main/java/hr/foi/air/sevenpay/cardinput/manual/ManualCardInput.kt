package hr.foi.air.sevenpay.cardinput.manual

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import hr.foi.air.sevenpay.cardinput.CardInput
import hr.foi.air.sevenpay.cardinput.ui.CardForm
import hr.foi.air.sevenpay.core.model.Card

class ManualCardInput : CardInput {
    override val name: String = "Ručni unos"

    @Composable
    override fun Content(modifier: Modifier, onCardChange: (Card?) -> Unit) {
        CardForm(onCardChange = onCardChange, modifier = modifier)
    }
}
