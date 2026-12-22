package hr.foi.air.sevenpay.ui.catalogue.list

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.ArticleFilter
import hr.foi.air.sevenpay.ui.catalogue.formatPriceInput
import hr.foi.air.sevenpay.ui.catalogue.parsePriceInput
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.CreamBackground
import hr.foi.air.sevenpay.ui.theme.Raspberry

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ArticleFilterSheet(
    filter: ArticleFilter,
    onApply: (ArticleFilter) -> Unit,
    onClear: () -> Unit,
    onDismiss: () -> Unit
) {
    var minText by rememberSaveable { mutableStateOf(filter.minPrice?.let(::formatPriceInput).orEmpty()) }
    var maxText by rememberSaveable { mutableStateOf(filter.maxPrice?.let(::formatPriceInput).orEmpty()) }
    var inStock by rememberSaveable { mutableStateOf(filter.inStock) }

    val minPrice = parsePriceInput(minText)
    val maxPrice = parsePriceInput(maxText)
    val invalidMin = minText.isNotBlank() && minPrice == null
    val invalidMax = maxText.isNotBlank() && maxPrice == null
    val invalidRange = minPrice != null && maxPrice != null && minPrice > maxPrice
    val priceError = when {
        invalidMin || invalidMax -> "Upiši cijenu u eurima, npr. 3,80."
        invalidRange -> "Najniža cijena ne može biti veća od najviše."
        else -> null
    }

    ModalBottomSheet(
        onDismissRequest = onDismiss,
        // Opened in full, so the buttons are always visible.
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true),
        containerColor = CreamBackground
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp)
                .padding(bottom = 24.dp)
        ) {
            Text("Filteri", fontSize = 22.sp, fontWeight = FontWeight.Bold)

            SectionTitle("Cijena (€)")
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                PriceField("Od", minText, { minText = it }, isError = invalidMin || invalidRange, Modifier.weight(1f))
                PriceField("Do", maxText, { maxText = it }, isError = invalidMax || invalidRange, Modifier.weight(1f))
            }
            if (priceError != null) {
                Spacer(Modifier.height(4.dp))
                Text(priceError, fontSize = 12.sp, color = MaterialTheme.colorScheme.error)
            }

            SectionTitle("Dostupnost")
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OptionChip("Svi", selected = inStock == null) { inStock = null }
                OptionChip("Dostupno", selected = inStock == true) { inStock = true }
                OptionChip("Nedostupno", selected = inStock == false) { inStock = false }
            }

            Spacer(Modifier.height(24.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                OutlinedButton(
                    onClick = onClear,
                    modifier = Modifier.weight(1f),
                    shape = RoundedCornerShape(14.dp),
                    border = BorderStroke(1.dp, Raspberry),
                    colors = ButtonDefaults.outlinedButtonColors(contentColor = Raspberry)
                ) {
                    Text("Očisti filtre", fontWeight = FontWeight.SemiBold)
                }
                Button(
                    onClick = { onApply(filter.copy(minPrice = minPrice, maxPrice = maxPrice, inStock = inStock)) },
                    enabled = priceError == null,
                    modifier = Modifier.weight(1f),
                    shape = RoundedCornerShape(14.dp),
                    colors = ButtonDefaults.buttonColors(containerColor = Raspberry)
                ) {
                    Text("Primijeni", fontWeight = FontWeight.SemiBold)
                }
            }
        }
    }
}

@Composable
private fun SectionTitle(text: String) {
    Spacer(Modifier.height(20.dp))
    Text(text, fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
    Spacer(Modifier.height(8.dp))
}

@Composable
private fun OptionChip(label: String, selected: Boolean, onClick: () -> Unit) {
    FilterChip(
        selected = selected,
        onClick = onClick,
        label = { Text(label) },
        colors = FilterChipDefaults.filterChipColors(
            containerColor = Color.White,
            labelColor = Raspberry,
            selectedContainerColor = Raspberry,
            selectedLabelColor = Color.White
        )
    )
}

@Composable
private fun PriceField(
    label: String,
    text: String,
    onTextChange: (String) -> Unit,
    isError: Boolean,
    modifier: Modifier = Modifier
) {
    OutlinedTextField(
        value = text,
        onValueChange = onTextChange,
        modifier = modifier,
        label = { Text(label) },
        isError = isError,
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
        shape = RoundedCornerShape(14.dp),
        colors = OutlinedTextFieldDefaults.colors(
            focusedContainerColor = Color.White,
            unfocusedContainerColor = Color.White,
            focusedBorderColor = Raspberry,
            unfocusedBorderColor = Border
        )
    )
}
