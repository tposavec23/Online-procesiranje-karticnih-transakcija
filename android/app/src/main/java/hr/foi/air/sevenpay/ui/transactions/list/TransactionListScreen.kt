package hr.foi.air.sevenpay.ui.transactions.list

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.KeyboardArrowRight
import androidx.compose.material.icons.outlined.BarChart
import androidx.compose.material.icons.outlined.Check
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.HourglassEmpty
import androidx.compose.material.icons.outlined.Receipt
import androidx.compose.material.icons.outlined.WarningAmber
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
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
import hr.foi.air.sevenpay.core.model.Transaction
import hr.foi.air.sevenpay.core.model.TransactionStatus
import hr.foi.air.sevenpay.ui.catalogue.formatPrice
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.InStockBackground
import hr.foi.air.sevenpay.ui.theme.InStockText
import hr.foi.air.sevenpay.ui.theme.LightRose
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.UnavailableBackground
import hr.foi.air.sevenpay.ui.theme.UnavailableText
import java.time.LocalDate
import java.time.format.DateTimeFormatter

private val DATE_FORMAT: DateTimeFormatter = DateTimeFormatter.ofPattern("dd.MM.yyyy.")
private val TIME_FORMAT: DateTimeFormatter = DateTimeFormatter.ofPattern("HH:mm")
private val DeclinedBackground = Color(0xFFFCE6E1)
private val DeclinedText = Color(0xFF9B1C1C)

@Composable
fun TransactionListScreen(
    state: TransactionListUiState,
    onRetry: () -> Unit,
    onTransactionClick: (String) -> Unit,
    onSalesTotalClick: () -> Unit,
    onBrowseArticlesClick: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(16.dp)
    ) {
        Text(text = "Transakcije", fontSize = 28.sp, fontWeight = FontWeight.Bold)
        Spacer(Modifier.height(16.dp))

        if (state != TransactionListUiState.Empty) {
            SalesTotalCard(onClick = onSalesTotalClick)
            Spacer(Modifier.height(16.dp))
        }

        when (state) {
            TransactionListUiState.Loading -> Box(
                modifier = Modifier.fillMaxSize(),
                contentAlignment = Alignment.Center
            ) {
                CircularProgressIndicator()
            }

            TransactionListUiState.Empty -> EmptyContent(onBrowseArticlesClick)

            is TransactionListUiState.Error -> Column(
                modifier = Modifier.fillMaxSize(),
                verticalArrangement = Arrangement.Center,
                horizontalAlignment = Alignment.CenterHorizontally
            ) {
                Text(text = state.message, textAlign = TextAlign.Center)
                Spacer(Modifier.height(16.dp))
                Button(onClick = onRetry) { Text("Pokušaj ponovno") }
            }

            is TransactionListUiState.Success -> LazyColumn(
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                state.days.forEach { day ->
                    item(key = day.date.toString()) {
                        Text(
                            text = dayTitle(day.date),
                            fontSize = 12.sp,
                            fontWeight = FontWeight.Bold,
                            color = SecondaryText
                        )
                    }
                    items(day.transactions, key = { it.transaction.id }) { row ->
                        TransactionCard(row, onClick = { onTransactionClick(row.transaction.id) })
                    }
                }
            }
        }
    }
}

private fun dayTitle(date: LocalDate): String {
    val today = LocalDate.now()
    val formatted = date.format(DATE_FORMAT)
    return when (date) {
        today -> "DANAS · $formatted"
        today.minusDays(1) -> "JUČER · $formatted"
        else -> formatted
    }
}

@Composable
private fun SalesTotalCard(onClick: () -> Unit) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Raspberry, contentColor = Color.White)
    ) {
        Row(
            modifier = Modifier.padding(14.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(imageVector = Icons.Outlined.BarChart, contentDescription = null)
            Spacer(Modifier.width(14.dp))
            Column(modifier = Modifier.weight(1f)) {
                Text(text = "Ukupna prodaja", fontWeight = FontWeight.Bold)
                Text(text = "Zbroj odobrenih za razdoblje", fontSize = 12.sp)
            }
            Icon(imageVector = Icons.AutoMirrored.Outlined.KeyboardArrowRight, contentDescription = null)
        }
    }
}

// How a transaction looks in the list, by its status and the reason it was declined.
internal data class StatusStyle(val label: String, val background: Color, val color: Color)

internal fun statusStyle(status: TransactionStatus?): StatusStyle = when (status) {
    TransactionStatus.APPROVED -> StatusStyle("Odobrena", InStockBackground, InStockText)
    TransactionStatus.DECLINED -> StatusStyle("Odbijena", DeclinedBackground, DeclinedText)
    TransactionStatus.PENDING -> StatusStyle("U obradi", UnavailableBackground, UnavailableText)
    null -> StatusStyle("Nepoznato", UnavailableBackground, UnavailableText)
}

private fun detail(transaction: Transaction): String = when (transaction.declineReason) {
    DeclineReason.BANK_UNAVAILABLE -> "banka nije dostupna"
    DeclineReason.UNKNOWN_BANK -> "nepoznata banka"
    else -> "**** ${transaction.cardLast4}"
}

@Composable
private fun TransactionCard(row: TransactionRow, onClick: () -> Unit) {
    val transaction = row.transaction
    val style = statusStyle(transaction.status)
    val icon = when {
        transaction.declineReason == DeclineReason.BANK_UNAVAILABLE ||
                transaction.declineReason == DeclineReason.UNKNOWN_BANK -> Icons.Outlined.WarningAmber
        transaction.status == TransactionStatus.APPROVED -> Icons.Outlined.Check
        transaction.status == TransactionStatus.DECLINED -> Icons.Outlined.Close
        else -> Icons.Outlined.HourglassEmpty
    }

    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(14.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Row(
            modifier = Modifier.padding(12.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Box(
                modifier = Modifier
                    .size(40.dp)
                    .background(style.background, RoundedCornerShape(10.dp)),
                contentAlignment = Alignment.Center
            ) {
                Icon(imageVector = icon, contentDescription = null, tint = style.color)
            }
            Spacer(Modifier.width(12.dp))
            Column(modifier = Modifier.weight(1f)) {
                Text(text = formatPrice(transaction.amount), fontWeight = FontWeight.Bold)
                Text(
                    text = "${row.time.format(TIME_FORMAT)} · ${detail(transaction)}",
                    fontSize = 12.sp,
                    color = SecondaryText
                )
            }
            Text(
                text = style.label,
                fontSize = 12.sp,
                fontWeight = FontWeight.Medium,
                color = style.color,
                modifier = Modifier
                    .background(style.background, RoundedCornerShape(50))
                    .padding(horizontal = 10.dp, vertical = 4.dp)
            )
        }
    }
}

@Composable
private fun EmptyContent(onBrowseArticlesClick: () -> Unit) {
    Column(
        modifier = Modifier.fillMaxSize(),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally
    ) {
        Box(
            modifier = Modifier
                .size(72.dp)
                .background(LightRose, RoundedCornerShape(18.dp)),
            contentAlignment = Alignment.Center
        ) {
            Icon(imageVector = Icons.Outlined.Receipt, contentDescription = null, tint = Raspberry)
        }
        Spacer(Modifier.height(16.dp))
        Text(text = "Još nema transakcija", fontSize = 18.sp, fontWeight = FontWeight.Bold)
        Spacer(Modifier.height(8.dp))
        Text(
            text = "Transakcije se pojavljuju ovdje nakon prve naplate.",
            fontSize = 13.sp,
            color = SecondaryText,
            textAlign = TextAlign.Center
        )
        Spacer(Modifier.height(20.dp))
        Button(onClick = onBrowseArticlesClick, modifier = Modifier.fillMaxWidth()) {
            Text("Pregledaj artikle")
        }
    }
}