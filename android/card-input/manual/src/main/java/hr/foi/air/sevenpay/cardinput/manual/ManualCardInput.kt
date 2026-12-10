package hr.foi.air.sevenpay.cardinput.manual

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.cardinput.CardInput
import hr.foi.air.sevenpay.core.model.Card

private const val SHOWN_NUMBER_LENGTH = 16

class ManualCardInput : CardInput {
    override val name: String = "Ručni unos"

    @Composable
    override fun Content(modifier: Modifier, onCardChange: (Card?) -> Unit) {
        ManualCardForm(modifier = modifier, onCardChange = onCardChange)
    }
}

@Composable
private fun ManualCardForm(modifier: Modifier, onCardChange: (Card?) -> Unit) {
    // Plain remember, not rememberSaveable: the card number must not end up in saved state.
    var number by remember { mutableStateOf("") }
    var expiry by remember { mutableStateOf("") } // MMYY
    var showNumberError by remember { mutableStateOf(false) }

    fun reportCard() {
        onCardChange(toYymm(expiry)?.let { Card.createOrNull(number, it) })
    }

    val yymm = toYymm(expiry)
    val showExpiryError = yymm != null && !Card.isValidExpiry(yymm)

    Column(modifier = modifier) {
        CardPicture(number = number, expiry = expiry)
        Spacer(Modifier.height(12.dp))
        CardField(
            label = "Broj kartice",
            value = number,
            onValueChange = { value ->
                number = value.filter { it in '0'..'9' }.take(Card.MAX_NUMBER_LENGTH)
                showNumberError = false
                reportCard()
            },
            errorMessage = if (showNumberError) "Broj kartice nije ispravan." else null,
            imeAction = ImeAction.Next,
            modifier = Modifier.onFocusChanged { focus ->
                if (!focus.hasFocus) showNumberError = number.isNotEmpty() && !Card.isValidNumber(number)
            }
        )
        Spacer(Modifier.height(12.dp))
        CardField(
            label = "Datum isteka (MM/GG)",
            value = expiry,
            onValueChange = { value ->
                expiry = value.filter { it in '0'..'9' }.take(EXPIRY_LENGTH)
                reportCard()
            },
            errorMessage = if (showExpiryError) "Datum isteka nije ispravan." else null,
            imeAction = ImeAction.Done,
            visualTransformation = ExpiryVisualTransformation
        )
    }
}

@Composable
private fun CardPicture(number: String, expiry: String) {
    val textColor = MaterialTheme.colorScheme.onPrimary
    val shownNumber = number.padEnd(SHOWN_NUMBER_LENGTH, '•').chunked(4).joinToString(" ")
    val shownExpiry = expiry.padEnd(EXPIRY_LENGTH, '•').let { it.take(2) + "/" + it.drop(2) }

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .background(MaterialTheme.colorScheme.primary, RoundedCornerShape(16.dp))
            .padding(16.dp)
    ) {
        Text("7pay", color = textColor, fontSize = 18.sp, fontWeight = FontWeight.Bold)
        Spacer(Modifier.height(16.dp))
        Text(shownNumber, color = textColor, fontSize = 20.sp, fontWeight = FontWeight.SemiBold, letterSpacing = 1.sp)
        Spacer(Modifier.height(8.dp))
        Row {
            Text("ISTEK ", color = textColor.copy(alpha = 0.7f), fontSize = 12.sp)
            Text(shownExpiry, color = textColor, fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
        }
    }
}

@Composable
private fun CardField(
    label: String,
    value: String,
    onValueChange: (String) -> Unit,
    errorMessage: String?,
    imeAction: ImeAction,
    modifier: Modifier = Modifier,
    visualTransformation: VisualTransformation = VisualTransformation.None
) {
    Column(modifier = modifier) {
        Text(label, fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = MaterialTheme.colorScheme.onSurface)
        Spacer(Modifier.height(6.dp))
        OutlinedTextField(
            value = value,
            onValueChange = onValueChange,
            singleLine = true,
            isError = errorMessage != null,
            supportingText = errorMessage?.let { { Text(it) } },
            visualTransformation = visualTransformation,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number, imeAction = imeAction),
            shape = RoundedCornerShape(12.dp),
            colors = OutlinedTextFieldDefaults.colors(
                focusedContainerColor = Color.White,
                unfocusedContainerColor = Color.White,
                errorContainerColor = Color.White,
                unfocusedBorderColor = MaterialTheme.colorScheme.outline,
                focusedBorderColor = MaterialTheme.colorScheme.primary
            ),
            modifier = Modifier.fillMaxWidth()
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2)
@Composable
private fun ManualCardFormPreview() {
    MaterialTheme {
        ManualCardForm(modifier = Modifier.padding(16.dp), onCardChange = {})
    }
}
