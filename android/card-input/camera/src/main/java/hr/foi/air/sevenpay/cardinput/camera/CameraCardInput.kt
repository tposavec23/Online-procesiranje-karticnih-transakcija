package hr.foi.air.sevenpay.cardinput.camera

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import hr.foi.air.sevenpay.cardinput.CardInput
import hr.foi.air.sevenpay.core.model.Card

class CameraCardInput : CardInput {
    override val name: String = "Skeniranje kamerom"

    @Composable
    override fun Content(modifier: Modifier, onCardChange: (Card?) -> Unit) {
        CameraCard(modifier = modifier, onCardChange = onCardChange)
    }
}
