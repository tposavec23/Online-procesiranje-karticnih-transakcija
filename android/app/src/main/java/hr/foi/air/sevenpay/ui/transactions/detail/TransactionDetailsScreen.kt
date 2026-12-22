package hr.foi.air.sevenpay.ui.transactions.detail

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.outlined.Lock
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.DeclineReason
import hr.foi.air.sevenpay.ui.catalogue.formatPrice
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.LightRose
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.transactions.list.statusStyle
import java.time.format.DateTimeFormatter

private val DATE_TIME_FORMAT: DateTimeFormatter = DateTimeFormatter.ofPattern("dd.MM.yyyy. HH:mm")

@Composable
fun TransactionDetailsScreen(
    state: TransactionDetailsUiState,
    onBack: () -> Unit,
    onRetry: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(16.dp),
        horizontalAlignment = Alignment.CenterHorizontally
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically
        ) {
            IconButton(onClick = onBack) {
                Icon(imageVector = Icons.AutoMirrored.Outlined.ArrowBack, contentDescription = "Natrag")
            }
            Text(text = "Detalji transakcije", fontSize = 22.sp, fontWeight = FontWeight.Bold)
        }
        Spacer(Modifier.height(16.dp))

        when (state) {
            TransactionDetailsUiState.Loading -> CircularProgressIndicator()

            is TransactionDetailsUiState.Error -> {
                Text(text = state.message, textAlign = TextAlign.Center)
                Spacer(Modifier.height(16.dp))
                Button(onClick = onRetry) { Text("Pokušaj ponovno") }
            }

            is TransactionDetailsUiState.Success -> {
                Details(state)
                Spacer(Modifier.height(24.dp))
                OutlinedButton(onClick = onBack, modifier = Modifier.fillMaxWidth()) {
                    Text("Natrag na transakcije")
                }
            }
        }
    }
}

@Composable
private fun Details(state: TransactionDetailsUiState.Success) {
    val transaction = state.transaction
    val style = statusStyle(transaction.status)

    DetailsCard {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(20.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Text(text = "Iznos", fontSize = 13.sp, color = SecondaryText)
            Text(text = formatPrice(transaction.amount), fontSize = 34.sp, fontWeight = FontWeight.Bold)
            Spacer(Modifier.height(8.dp))
            Text(
                text = style.label,
                fontSize = 12.sp,
                fontWeight = FontWeight.Medium,
                color = style.color,
                modifier = Modifier
                    .background(style.background, RoundedCornerShape(50))
                    .padding(horizontal = 12.dp, vertical = 4.dp)
            )
        }
    }
    Spacer(Modifier.height(12.dp))

    val rows = listOfNotNull(
        "ID transakcije" to transaction.id,
        "Datum i vrijeme" to state.createdAt.format(DATE_TIME_FORMAT),
        "Zadnja izmjena" to state.updatedAt.format(DATE_TIME_FORMAT),
        transaction.declineReason?.let { "Razlog odbijanja" to reasonLabel(it) },
        "Banka" to bankLabel(transaction.bank),
        "Kartica" to "**** ${transaction.cardLast4}",
        "ID trgovca" to transaction.merchantId.toString(),
        transaction.idempotencyKey?.let { "Idempotency ključ" to it }
    )

    DetailsCard {
        Column(modifier = Modifier.padding(horizontal = 16.dp)) {
            rows.forEachIndexed { index, (label, value) ->
                if (index > 0) HorizontalDivider(color = Border)
                DetailRow(label, value)
            }
        }
    }
    Spacer(Modifier.height(12.dp))

    Row(
        modifier = Modifier
            .fillMaxWidth()
            .background(LightRose, RoundedCornerShape(14.dp))
            .padding(14.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(imageVector = Icons.Outlined.Lock, contentDescription = null)
        Spacer(Modifier.width(12.dp))
        Text(
            text = "Puni broj kartice se ne sprema; prikazuju se samo zadnje četiri znamenke.",
            fontSize = 13.sp
        )
    }
}

@Composable
private fun DetailsCard(content: @Composable () -> Unit) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        content()
    }
}

@Composable
private fun DetailRow(label: String, value: String) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 12.dp),
        horizontalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        Text(text = label, fontSize = 14.sp, color = SecondaryText)
        // Takes the rest of the row, so a long id wraps.
        Text(
            text = value,
            fontSize = 14.sp,
            fontWeight = FontWeight.SemiBold,
            textAlign = TextAlign.End,
            modifier = Modifier.weight(1f)
        )
    }
}

private fun bankLabel(bank: String?): String = when (bank) {
    "bank1" -> "Banka 1"
    "bank2" -> "Banka 2"
    null, "" -> "—"
    else -> bank
}

private fun reasonLabel(reason: DeclineReason): String = when (reason) {
    DeclineReason.ISSUER_DECLINED -> "Banka je odbila"
    DeclineReason.BANK_UNAVAILABLE -> "Banka nije dostupna"
    DeclineReason.UNKNOWN_BANK -> "Nepoznata banka"
}