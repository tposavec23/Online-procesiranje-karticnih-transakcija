package hr.foi.air.sevenpay.cardinput.manual

import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.input.OffsetMapping
import androidx.compose.ui.text.input.TransformedText
import androidx.compose.ui.text.input.VisualTransformation

internal const val EXPIRY_LENGTH = 4

// Null until all four digits are typed.
internal fun toYymm(mmyy: String): String? =
    if (mmyy.length == EXPIRY_LENGTH) mmyy.substring(2) + mmyy.substring(0, 2) else null

internal object ExpiryVisualTransformation : VisualTransformation {
    override fun filter(text: AnnotatedString): TransformedText {
        val digits = text.text
        val shown = if (digits.length > 2) digits.take(2) + "/" + digits.drop(2) else digits

        return TransformedText(AnnotatedString(shown), ExpiryOffsetMapping)
    }
}

// Offsets after the month move by one, because of the slash.
private object ExpiryOffsetMapping : OffsetMapping {
    override fun originalToTransformed(offset: Int): Int = if (offset <= 2) offset else offset + 1

    override fun transformedToOriginal(offset: Int): Int = if (offset <= 2) offset else offset - 1
}
