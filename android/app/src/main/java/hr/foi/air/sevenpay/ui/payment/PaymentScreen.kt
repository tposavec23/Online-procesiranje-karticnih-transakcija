package hr.foi.air.sevenpay.ui.payment

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.fitInside
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ArrowBackIosNew
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.WindowInsetsRulers
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.ui.catalogue.formatPrice
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.DeactivatedRed
import hr.foi.air.sevenpay.ui.theme.PrimaryText
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SegmentBackground
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme

@Composable
fun PaymentScreen(
    total: Long,
    inputNames: List<String>,
    selectedName: String?,
    onSelectInput: (String) -> Unit,
    canPay: Boolean,
    errorMessage: String?,
    onPay: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
    cardInput: @Composable () -> Unit
) {
    Column(
        modifier = modifier
            .fillMaxSize()
            .fitInside(WindowInsetsRulers.Ime.current)
    ) {
        Column(
            modifier = Modifier
                .weight(1f)
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp)
        ) {
            Spacer(Modifier.height(12.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(
                    modifier = Modifier
                        .size(48.dp)
                        .clip(RoundedCornerShape(14.dp))
                        .background(SegmentBackground)
                        .border(1.dp, Border, RoundedCornerShape(14.dp))
                        .clickable(onClick = onBack),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(
                        imageVector = Icons.Rounded.ArrowBackIosNew,
                        contentDescription = "Natrag u košaricu",
                        tint = PrimaryText,
                        modifier = Modifier.size(18.dp)
                    )
                }
                Spacer(Modifier.width(12.dp))
                Text("Naplata", fontSize = 22.sp, fontWeight = FontWeight.Bold)
            }
            Spacer(Modifier.height(12.dp))

            AmountCard(total)
            Spacer(Modifier.height(12.dp))

            if (inputNames.isEmpty()) {
                Text("Nijedan način unosa kartice nije dostupan.", color = SecondaryText)
            } else {
                Text("Način unosa kartice", fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = PrimaryText)
                Spacer(Modifier.height(6.dp))
                InputSelector(names = inputNames, selected = selectedName, onSelect = onSelectInput)
                Spacer(Modifier.height(12.dp))
                cardInput()
            }
            Spacer(Modifier.height(8.dp))
        }

        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            errorMessage?.let {
                Text(
                    text = it,
                    color = DeactivatedRed,
                    fontSize = 14.sp,
                    textAlign = TextAlign.Center,
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(bottom = 12.dp)
                )
            }
            Button(
                onClick = onPay,
                enabled = canPay,
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Raspberry,
                    contentColor = Color.White,
                    disabledContainerColor = Raspberry.copy(alpha = 0.6f),
                    disabledContentColor = Color.White
                ),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp)
            ) {
                Text("Naplati ${formatPrice(total)}", fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
            }
            Spacer(Modifier.height(8.dp))
            TextButton(onClick = onBack) {
                Text("Natrag u košaricu", color = Raspberry, fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
            }
        }
    }
}

@Composable
private fun AmountCard(total: Long) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Column(modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp)) {
            Text("Iznos za naplatu", fontSize = 13.sp, color = SecondaryText)
            Spacer(Modifier.height(2.dp))
            Text(formatPrice(total), fontSize = 24.sp, fontWeight = FontWeight.Bold, color = PrimaryText)
        }
    }
}

@Composable
private fun InputSelector(names: List<String>, selected: String?, onSelect: (String) -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .background(SegmentBackground, RoundedCornerShape(14.dp))
            .padding(4.dp)
    ) {
        names.forEach { name ->
            val isSelected = name == selected
            Box(
                modifier = Modifier
                    .weight(1f)
                    .height(44.dp)
                    .clip(RoundedCornerShape(10.dp))
                    .background(if (isSelected) Color.White else Color.Transparent)
                    .clickable { onSelect(name) },
                contentAlignment = Alignment.Center
            ) {
                Text(
                    text = name,
                    fontSize = 15.sp,
                    fontWeight = if (isSelected) FontWeight.SemiBold else FontWeight.Medium,
                    color = if (isSelected) PrimaryText else SecondaryText
                )
            }
        }
    }
}

@Preview(showBackground = true, backgroundColor = 0xFFFFF8F2, heightDp = 800)
@Composable
private fun PaymentScreenPreview() {
    SevenPayTheme {
        PaymentScreen(
            total = 820,
            inputNames = listOf("Ručni unos", "Skeniranje"),
            selectedName = "Ručni unos",
            onSelectInput = {},
            canPay = false,
            errorMessage = null,
            onPay = {},
            onBack = {}
        ) {
            Text("Ovdje je unos odabranog načina.", color = SecondaryText)
        }
    }
}
