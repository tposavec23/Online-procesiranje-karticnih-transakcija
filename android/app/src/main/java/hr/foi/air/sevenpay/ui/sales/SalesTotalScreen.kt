package hr.foi.air.sevenpay.ui.sales

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.ui.catalogue.formatPrice
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import java.time.LocalDate
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.CalendarMonth
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import java.time.Instant
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import androidx.compose.foundation.layout.Box
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.HorizontalDivider
import hr.foi.air.sevenpay.ui.theme.DarkRaspberry
import hr.foi.air.sevenpay.ui.theme.LightRose
import hr.foi.air.sevenpay.ui.theme.Raspberry
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material3.IconButton

@Composable
fun SalesTotalScreen(
    state: SalesTotalUiState,
    onBack: () -> Unit,
    onPeriodSelect: (QuickPeriod) -> Unit,
    onFromChange: (LocalDate) -> Unit,
    onToChange: (LocalDate) -> Unit,
    onRetry: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(16.dp)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = onBack) {
                Icon(imageVector = Icons.AutoMirrored.Outlined.ArrowBack, contentDescription = "Natrag")
            }
            Text(text = "Ukupna prodaja", fontSize = 28.sp, fontWeight = FontWeight.Bold)
        }
        Spacer(Modifier.height(16.dp))

        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            QuickPeriod.entries.forEach { period ->
                FilterChip(
                    selected = state.period == period,
                    onClick = { onPeriodSelect(period) },
                    label = { Text(period.label) },
                    shape = RoundedCornerShape(50),
                    colors = FilterChipDefaults.filterChipColors(
                        containerColor = Color.White,
                        selectedContainerColor = LightRose,
                        selectedLabelColor = Raspberry
                    )
                )
            }
        }
        Spacer(Modifier.height(12.dp))

        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            DateField(label = "Od", date = state.from, onDateChange = onFromChange, modifier = Modifier.weight(1f))
            DateField(label = "Do", date = state.to, onDateChange = onToChange, modifier = Modifier.weight(1f))
        }
        Spacer(Modifier.height(24.dp))

        when (val result = state.result) {
            SalesTotalResult.Idle, SalesTotalResult.Loading -> Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(top = 32.dp),
                contentAlignment = Alignment.Center
            ) {
                CircularProgressIndicator()
            }

            is SalesTotalResult.Success -> {
                TotalCard(from = state.from, to = state.to, total = result.total.total)
                Spacer(Modifier.height(12.dp))
                CountsCard(approved = result.total.approvedCount, declined = result.total.declinedCount)
            }

            is SalesTotalResult.Error -> Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(top = 32.dp),
                horizontalAlignment = Alignment.CenterHorizontally
            ) {
                Text(text = result.message, textAlign = TextAlign.Center)
                Spacer(Modifier.height(16.dp))
                Button(onClick = onRetry) { Text("Pokušaj ponovno") }
            }
        }
    }
}

// The dark card with the period and the approved total, as in the sketch.
@Composable
private fun TotalCard(from: LocalDate, to: LocalDate, total: Long) {
    val period = if (from == to) from.format(DATE_FORMAT) else "${from.format(DATE_FORMAT)} – ${to.format(DATE_FORMAT)}"

    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(20.dp),
        colors = CardDefaults.cardColors(containerColor = DarkRaspberry)
    ) {
        Column(modifier = Modifier.padding(20.dp)) {
            Text(text = period, fontSize = 13.sp, color = Color.White.copy(alpha = 0.8f))
            Spacer(Modifier.height(8.dp))
            Text(text = formatPrice(total), fontSize = 40.sp, fontWeight = FontWeight.Bold, color = Color.White)
            Text(text = "Ukupno odobreno", fontSize = 14.sp, color = Color.White.copy(alpha = 0.8f))
        }
    }
}

@Composable
private fun CountsCard(approved: Int, declined: Int) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Column(modifier = Modifier.padding(horizontal = 16.dp)) {
            CountRow(label = "Odobrenih transakcija", count = approved)
            HorizontalDivider(color = Border)
            CountRow(label = "Odbijenih (nisu u zbroju)", count = declined)
        }
    }
}

@Composable
private fun CountRow(label: String, count: Int) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(text = label, fontSize = 15.sp, color = SecondaryText, modifier = Modifier.weight(1f))
        Text(text = count.toString(), fontSize = 15.sp, fontWeight = FontWeight.SemiBold)
    }
}

private val DATE_FORMAT: DateTimeFormatter = DateTimeFormatter.ofPattern("d. M. yyyy.")

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun DateField(
    label: String,
    date: LocalDate,
    onDateChange: (LocalDate) -> Unit,
    modifier: Modifier = Modifier
) {
    var showPicker by remember { mutableStateOf(false) }

    Card(
        onClick = { showPicker = true },
        modifier = modifier,
        shape = RoundedCornerShape(14.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text(text = label, fontSize = 12.sp, color = SecondaryText)
                Text(text = date.format(DATE_FORMAT), fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
            }
            Icon(imageVector = Icons.Outlined.CalendarMonth, contentDescription = null, tint = SecondaryText)
        }
    }

    if (showPicker) {
        // The picker works in UTC milliseconds at midnight, so the date is converted in UTC both ways.
        val pickerState = rememberDatePickerState(
            initialSelectedDateMillis = date.atStartOfDay(ZoneOffset.UTC).toInstant().toEpochMilli()
        )
        DatePickerDialog(
            onDismissRequest = { showPicker = false },
            confirmButton = {
                TextButton(onClick = {
                    pickerState.selectedDateMillis?.let { millis ->
                        onDateChange(Instant.ofEpochMilli(millis).atZone(ZoneOffset.UTC).toLocalDate())
                    }
                    showPicker = false
                }) { Text("U redu") }
            },
            dismissButton = {
                TextButton(onClick = { showPicker = false }) { Text("Odustani") }
            }
        ) {
            DatePicker(state = pickerState)
        }
    }
}