package hr.foi.air.sevenpay.ui.payment

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.QuestionMark
import androidx.compose.material.icons.rounded.Warning
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.DeclineReason
import hr.foi.air.sevenpay.core.model.Transaction
import hr.foi.air.sevenpay.core.model.TransactionStatus
import hr.foi.air.sevenpay.ui.catalogue.formatPrice
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.DeactivatedRed
import hr.foi.air.sevenpay.ui.theme.InStockBackground
import hr.foi.air.sevenpay.ui.theme.InStockText
import hr.foi.air.sevenpay.ui.theme.LightRose
import hr.foi.air.sevenpay.ui.theme.LowStockBackground
import hr.foi.air.sevenpay.ui.theme.LowStockText
import hr.foi.air.sevenpay.ui.theme.PrimaryText
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException

// No back button and no actions: the charge must not be sent twice while the bank decides.
@Composable
fun PaymentProcessing(total: Long, cardLast4: String, modifier: Modifier = Modifier) {
    PaymentOutcome(
        badge = { CircularProgressIndicator(color = Raspberry, strokeWidth = 3.dp, modifier = Modifier.size(40.dp)) },
        title = "Obrađujemo plaćanje…",
        message = "Čekamo odgovor banke. Ne zatvaraj aplikaciju.",
        rows = listOf("Iznos" to formatPrice(total), "Kartica" to maskedCard(cardLast4)),
        modifier = modifier
    )
}

@Composable
fun PaymentApproved(
    transaction: Transaction,
    cartCleared: Boolean,
    onNewSale: () -> Unit,
    modifier: Modifier = Modifier
) {
    PaymentOutcome(
        badge = { OutcomeIcon(Icons.Rounded.Check, tint = InStockText, background = InStockBackground) },
        title = "Plaćanje je odobreno",
        message = "Kupac je platio. Transakcija je spremljena.",
        rows = transactionRows(transaction, status = "Odobrena"),
        warning = if (cartCleared) null else "Košarica nije ispražnjena. Isprazni je prije nove prodaje.",
        modifier = modifier
    ) {
        PrimaryButton(text = "Nova prodaja", onClick = onNewSale)
    }
}

@Composable
fun PaymentDeclined(
    transaction: Transaction,
    onTryAnotherCard: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier
) {
    PaymentOutcome(
        badge = { OutcomeIcon(Icons.Rounded.Close, tint = DeactivatedRed, background = LightRose) },
        title = "Plaćanje je odbijeno",
        message = "Banka je odbila plaćanje. Kupac nije platio.",
        rows = transactionRows(transaction, status = "Odbijena"),
        modifier = modifier
    ) {
        PrimaryButton(text = "Pokušaj drugom karticom", onClick = onTryAnotherCard)
        Spacer(Modifier.height(8.dp))
        SecondaryButton(text = "Natrag u košaricu", onClick = onBack)
    }
}

@Composable
fun PaymentBankUnavailable(
    transaction: Transaction,
    onRetry: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier
) {
    PaymentOutcome(
        badge = { OutcomeIcon(Icons.Rounded.Warning, tint = LowStockText, background = LowStockBackground) },
        title = "Banka nije dostupna",
        message = "Plaćanje nije provedeno i kupac nije terećen.",
        rows = listOf(
            "Iznos" to formatPrice(transaction.amount),
            "Status" to "Odbijena",
            "Razlog" to "Banka ne odgovara",
            "Kartica" to maskedCard(transaction.cardLast4)
        ),
        warning = "Pokušaj ponovno za nekoliko trenutaka.",
        modifier = modifier
    ) {
        PrimaryButton(text = "Pokušaj ponovno", onClick = onRetry)
        Spacer(Modifier.height(8.dp))
        SecondaryButton(text = "Natrag u košaricu", onClick = onBack)
    }
}

@Composable
fun PaymentUnknownBank(
    transaction: Transaction,
    onTryAnotherCard: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier
) {
    PaymentOutcome(
        badge = { OutcomeIcon(Icons.Rounded.Close, tint = DeactivatedRed, background = LightRose) },
        title = "Kartica nije prepoznata",
        message = "Kartica ne pripada nijednoj podržanoj banci.\nKupac nije platio.",
        rows = listOf(
            "Iznos" to formatPrice(transaction.amount),
            "Status" to "Odbijena",
            "Razlog" to "Nepoznata banka",
            "Kartica" to maskedCard(transaction.cardLast4)
        ),
        modifier = modifier
    ) {
        PrimaryButton(text = "Pokušaj drugom karticom", onClick = onTryAnotherCard)
        Spacer(Modifier.height(8.dp))
        SecondaryButton(text = "Natrag u košaricu", onClick = onBack)
    }
}

@Composable
fun PaymentUnknown(
    total: Long,
    cardLast4: String,
    onRetry: () -> Unit,
    onCancel: () -> Unit,
    modifier: Modifier = Modifier
) {
    PaymentOutcome(
        badge = { OutcomeIcon(Icons.Rounded.QuestionMark, tint = LowStockText, background = LowStockBackground) },
        title = "Ishod plaćanja nije poznat",
        message = "Banka nije potvrdila plaćanje ili odgovor nije stigao. " +
            "„Pokušaj ponovno” ne naplaćuje kupca dvaput.",
        rows = listOf("Iznos" to formatPrice(total), "Kartica" to maskedCard(cardLast4)),
        warning = "Ako odustaneš i naplatiš ponovno, kupac može biti terećen dvaput.",
        modifier = modifier
    ) {
        PrimaryButton(text = "Pokušaj ponovno", onClick = onRetry)
        Spacer(Modifier.height(8.dp))
        SecondaryButton(text = "Odustani", onClick = onCancel)
    }
}

@Composable
private fun PaymentOutcome(
    badge: @Composable () -> Unit,
    title: String,
    message: String,
    rows: List<Pair<String, String>>,
    modifier: Modifier = Modifier,
    warning: String? = null,
    actions: @Composable ColumnScope.() -> Unit = {}
) {
    Column(modifier = modifier.fillMaxSize()) {
        Column(
            modifier = Modifier
                .weight(1f)
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Spacer(Modifier.height(16.dp))
            Text(
                "Naplata",
                fontSize = 22.sp,
                fontWeight = FontWeight.Bold,
                modifier = Modifier.fillMaxWidth()
            )
            Spacer(Modifier.height(40.dp))
            badge()
            Spacer(Modifier.height(20.dp))
            Text(title, fontSize = 22.sp, fontWeight = FontWeight.Bold, textAlign = TextAlign.Center)
            Spacer(Modifier.height(8.dp))
            Text(message, fontSize = 15.sp, color = SecondaryText, textAlign = TextAlign.Center)
            Spacer(Modifier.height(24.dp))
            DetailsCard(rows)
            warning?.let {
                Spacer(Modifier.height(16.dp))
                Text(it, fontSize = 14.sp, color = LowStockText, textAlign = TextAlign.Center)
            }
            Spacer(Modifier.height(16.dp))
        }
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            content = actions
        )
    }
}

@Composable
private fun OutcomeIcon(icon: ImageVector, tint: Color, background: Color) {
    Box(
        modifier = Modifier
            .size(64.dp)
            .background(background, CircleShape),
        contentAlignment = Alignment.Center
    ) {
        Icon(imageVector = icon, contentDescription = null, tint = tint, modifier = Modifier.size(32.dp))
    }
}

@Composable
private fun DetailsCard(rows: List<Pair<String, String>>) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Column(modifier = Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            rows.forEach { (label, value) ->
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(label, fontSize = 14.sp, color = SecondaryText, modifier = Modifier.weight(1f))
                    Text(value, fontSize = 15.sp, fontWeight = FontWeight.SemiBold, color = PrimaryText)
                }
            }
        }
    }
}

@Composable
private fun PrimaryButton(text: String, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        shape = RoundedCornerShape(14.dp),
        colors = ButtonDefaults.buttonColors(containerColor = Raspberry, contentColor = Color.White),
        modifier = Modifier
            .fillMaxWidth()
            .height(52.dp)
    ) {
        Text(text, fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
    }
}

@Composable
private fun SecondaryButton(text: String, onClick: () -> Unit) {
    TextButton(onClick = onClick) {
        Text(text, color = Raspberry, fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
    }
}

private fun transactionRows(transaction: Transaction, status: String): List<Pair<String, String>> = listOf(
    "Iznos" to formatPrice(transaction.amount),
    "Status" to status,
    "Datum i vrijeme" to formatDateTime(transaction.createdAt),
    "Kartica" to maskedCard(transaction.cardLast4)
)

private fun maskedCard(last4: String): String = "**** $last4"

private val dateTimeFormat = DateTimeFormatter.ofPattern("dd.MM.yyyy. HH:mm")

// The server sends the time with its offset; it is shown in the phone's time zone.
private fun formatDateTime(isoDateTime: String): String =
    try {
        OffsetDateTime.parse(isoDateTime).atZoneSameInstant(ZoneId.systemDefault()).format(dateTimeFormat)
    } catch (e: DateTimeParseException) {
        isoDateTime
    }

private val sampleTransaction = Transaction(
    id = "019a3f2c-7d1e-7b40-9c11-5e2a8f0d4b77",
    merchantId = 1,
    amount = 1280,
    status = TransactionStatus.APPROVED,
    declineReason = null,
    bank = "bank1",
    cardLast4 = "4242",
    createdAt = "2026-12-05T12:42:10.123456Z",
    updatedAt = "2026-12-05T12:42:11.456789Z"
)

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun PaymentProcessingPreview() {
    SevenPayTheme {
        PaymentProcessing(total = 1280, cardLast4 = "4242")
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun PaymentApprovedPreview() {
    SevenPayTheme {
        PaymentApproved(transaction = sampleTransaction, cartCleared = true, onNewSale = {})
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun PaymentDeclinedPreview() {
    SevenPayTheme {
        PaymentDeclined(
            transaction = sampleTransaction.copy(status = TransactionStatus.DECLINED, cardLast4 = "0002"),
            onTryAnotherCard = {},
            onBack = {}
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun PaymentBankUnavailablePreview() {
    SevenPayTheme {
        PaymentBankUnavailable(
            transaction = sampleTransaction.copy(
                status = TransactionStatus.DECLINED,
                declineReason = DeclineReason.BANK_UNAVAILABLE
            ),
            onRetry = {},
            onBack = {}
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun PaymentUnknownBankPreview() {
    SevenPayTheme {
        PaymentUnknownBank(
            transaction = sampleTransaction.copy(
                status = TransactionStatus.DECLINED,
                declineReason = DeclineReason.UNKNOWN_BANK,
                cardLast4 = "0009"
            ),
            onTryAnotherCard = {},
            onBack = {}
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun PaymentUnknownPreview() {
    SevenPayTheme {
        PaymentUnknown(total = 1280, cardLast4 = "4242", onRetry = {}, onCancel = {})
    }
}
