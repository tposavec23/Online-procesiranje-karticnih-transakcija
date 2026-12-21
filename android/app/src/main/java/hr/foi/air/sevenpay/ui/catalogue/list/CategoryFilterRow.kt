package hr.foi.air.sevenpay.ui.catalogue.list

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import hr.foi.air.sevenpay.core.model.Category
import hr.foi.air.sevenpay.ui.theme.Raspberry

@Composable
fun CategoryFilterRow(
    categories: List<Category>,
    selectedCategoryId: Int?,
    onCategorySelected: (Int?) -> Unit,
    modifier: Modifier = Modifier
) {
    LazyRow(
        modifier = modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        item {
            CategoryFilterChip(
                name = "Svi",
                selected = selectedCategoryId == null,
                onClick = { onCategorySelected(null) }
            )
        }

        items(categories, key = { it.id }) { category ->
            CategoryFilterChip(
                name = category.name,
                selected = selectedCategoryId == category.id,
                onClick = { onCategorySelected(category.id) }
            )
        }
    }
}

@Composable
private fun CategoryFilterChip(
    name: String,
    selected: Boolean,
    onClick: () -> Unit
) {
    FilterChip(
        selected = selected,
        onClick = onClick,
        label = { Text(name) },
        colors = FilterChipDefaults.filterChipColors(
            containerColor = Color.White,
            labelColor = Raspberry,
            selectedContainerColor = Raspberry,
            selectedLabelColor = Color.White
        )
    )
}

@Preview(showBackground = true)
@Composable
private fun CategoryFilterRowPreview() {
    CategoryFilterRow(
        categories = listOf(
            Category(1, "Torte", ""),
            Category(2, "Kolači", ""),
            Category(3, "Peciva", ""),
            Category(4, "Pića", "")
        ),
        selectedCategoryId = 1,
        onCategorySelected = {}
    )
}