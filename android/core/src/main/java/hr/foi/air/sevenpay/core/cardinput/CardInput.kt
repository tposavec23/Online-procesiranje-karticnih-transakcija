package hr.foi.air.sevenpay.core.cardinput

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import hr.foi.air.sevenpay.core.model.Card

// The app finds implementations with ServiceLoader: each needs a no-argument constructor and a META-INF/services entry.
interface CardInput {
    val name: String

    // Calls onCardChange with the entered card, or null while it is not valid.
    // The card number must never be kept in saved state (rememberSaveable).
    @Composable
    fun Content(modifier: Modifier, onCardChange: (Card?) -> Unit)
}
