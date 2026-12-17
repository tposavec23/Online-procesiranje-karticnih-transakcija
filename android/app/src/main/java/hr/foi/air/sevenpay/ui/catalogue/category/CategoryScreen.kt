package hr.foi.air.sevenpay.ui.categories

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material.icons.outlined.Edit
import androidx.compose.material.icons.outlined.LocalOffer
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.Category
import hr.foi.air.sevenpay.ui.catalogue.category.CategoryUiState
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.CreamBackground
import hr.foi.air.sevenpay.ui.theme.LightRose
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme

@Composable
fun CategoryScreen(
    state: CategoryUiState,
    onRetry: () -> Unit,
    modifier: Modifier = Modifier,
    onAddCategory: ((String, () -> Unit) -> Unit)? = null,
    isCreating: Boolean = false,
    onEditCategory: ((Int, String, String, () -> Unit) -> Unit)? = null,
    isUpdating: Boolean = false,
    updateError: String? = null,
    onClearUpdateError: () -> Unit = {},
    onDeleteCategory: ((Int, () -> Unit) -> Unit)? = null,
    isDeleting: Boolean = false,
    deleteError: String? = null,
    onClearDeleteError: () -> Unit = {}
) {
    var newCategoryName by rememberSaveable {
        mutableStateOf("")
    }

    var selectedCategoryId by rememberSaveable {
        mutableStateOf<Int?>(null)
    }

    var categoryToDeleteId by rememberSaveable {
        mutableStateOf<Int?>(null)
    }

    val selectedCategory = (state as? CategoryUiState.Success)
        ?.categories
        ?.find { it.id == selectedCategoryId }

    val categoryToDelete = (state as? CategoryUiState.Success)
        ?.categories
        ?.find { it.id == categoryToDeleteId }

    val isBusy = isCreating || isUpdating || isDeleting

    Column(
        modifier = modifier
            .fillMaxSize()
            .background(CreamBackground)
            .padding(horizontal = 16.dp)
    ) {
        Spacer(Modifier.height(16.dp))

        Text(
            text = "Kategorije",
            fontSize = 28.sp,
            fontWeight = FontWeight.Bold
        )

        Spacer(Modifier.height(16.dp))

        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            OutlinedTextField(
                value = newCategoryName,
                onValueChange = {
                    newCategoryName = it.take(100)
                },
                enabled = !isBusy,
                modifier = Modifier.weight(1f),
                placeholder = {
                    Text("Nova kategorija")
                },
                singleLine = true,
                shape = RoundedCornerShape(14.dp),
                colors = OutlinedTextFieldDefaults.colors(
                    focusedContainerColor = Color.White,
                    unfocusedContainerColor = Color.White,
                    focusedBorderColor = Raspberry,
                    unfocusedBorderColor = Border
                )
            )

            Button(
                onClick = {
                    onAddCategory?.invoke(newCategoryName.trim()) {
                        newCategoryName = ""
                    }
                },
                enabled = newCategoryName.isNotBlank() &&
                        !isBusy &&
                        onAddCategory != null,
                modifier = Modifier.height(54.dp),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Raspberry
                )
            ) {
                if (isCreating) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(18.dp),
                        color = Color.White,
                        strokeWidth = 2.dp
                    )
                } else {
                    Icon(
                        imageVector = Icons.Default.Add,
                        contentDescription = null,
                        modifier = Modifier.size(18.dp)
                    )

                    Spacer(Modifier.width(4.dp))

                    Text("Dodaj")
                }
            }
        }

        Spacer(Modifier.height(12.dp))

        when (state) {
            CategoryUiState.Loading -> CenteredContent {
                CircularProgressIndicator(color = Raspberry)
            }

            is CategoryUiState.Error -> CenteredContent {
                Column(
                    horizontalAlignment = Alignment.CenterHorizontally
                ) {
                    Text(
                        text = state.message,
                        color = MaterialTheme.colorScheme.error,
                        textAlign = TextAlign.Center
                    )

                    Spacer(Modifier.height(12.dp))

                    Button(
                        onClick = onRetry,
                        colors = ButtonDefaults.buttonColors(
                            containerColor = Raspberry
                        )
                    ) {
                        Text("Pokušaj ponovno")
                    }
                }
            }

            is CategoryUiState.Success -> {
                Text(
                    text = "Ukupno kategorija: ${state.categories.size}",
                    fontSize = 14.sp,
                    color = SecondaryText
                )

                Spacer(Modifier.height(12.dp))

                if (state.categories.isEmpty()) {
                    CenteredContent {
                        Text(
                            text = "Trenutno nema kategorija.",
                            color = SecondaryText
                        )
                    }
                } else {
                    LazyColumn(
                        verticalArrangement = Arrangement.spacedBy(10.dp),
                        contentPadding = PaddingValues(bottom = 16.dp)
                    ) {
                        items(
                            items = state.categories,
                            key = { it.id }
                        ) { category ->
                            CategoryCard(
                                category = category,
                                onEdit = if (
                                    onEditCategory != null &&
                                    !isBusy
                                ) {
                                    {
                                        onClearUpdateError()
                                        selectedCategoryId = category.id
                                    }
                                } else {
                                    null
                                },
                                onDelete = if (
                                    onDeleteCategory != null &&
                                    !isBusy
                                ) {
                                    {
                                        onClearDeleteError()
                                        categoryToDeleteId = category.id
                                    }
                                } else {
                                    null
                                }
                            )
                        }
                    }
                }
            }
        }
    }

    if (selectedCategory != null) {
        EditCategoryDialog(
            category = selectedCategory,
            isUpdating = isUpdating,
            errorMessage = updateError,
            onDismiss = {
                selectedCategoryId = null
                onClearUpdateError()
            },
            onSave = { name, description ->
                onEditCategory?.invoke(
                    selectedCategory.id,
                    name,
                    description
                ) {
                    selectedCategoryId = null
                    onClearUpdateError()
                }
            }
        )
    }

    if (categoryToDelete != null) {
        DeleteCategoryDialog(
            category = categoryToDelete,
            isDeleting = isDeleting,
            errorMessage = deleteError,
            onDismiss = {
                categoryToDeleteId = null
                onClearDeleteError()
            },
            onConfirm = {
                onDeleteCategory?.invoke(categoryToDelete.id) {
                    categoryToDeleteId = null
                    onClearDeleteError()
                }
            }
        )
    }
}

@Composable
private fun CategoryCard(
    category: Category,
    onEdit: (() -> Unit)?,
    onDelete: (() -> Unit)?
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(14.dp),
        colors = CardDefaults.cardColors(
            containerColor = Color.White
        ),
        border = BorderStroke(1.dp, Border)
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(12.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Box(
                modifier = Modifier
                    .size(42.dp)
                    .background(
                        LightRose,
                        RoundedCornerShape(12.dp)
                    ),
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = Icons.Outlined.LocalOffer,
                    contentDescription = null,
                    tint = Raspberry,
                    modifier = Modifier.size(22.dp)
                )
            }

            Column(
                modifier = Modifier.weight(1f)
            ) {
                Text(
                    text = category.name,
                    fontSize = 16.sp,
                    fontWeight = FontWeight.SemiBold
                )

                if (category.description.isNotBlank()) {
                    Spacer(Modifier.height(4.dp))

                    Text(
                        text = category.description,
                        fontSize = 12.sp,
                        color = SecondaryText
                    )
                }
            }

            OutlinedIconButton(
                onClick = { onEdit?.invoke() },
                enabled = onEdit != null,
                modifier = Modifier.size(40.dp),
                shape = RoundedCornerShape(12.dp),
                border = BorderStroke(1.dp, Border)
            ) {
                Icon(
                    imageVector = Icons.Outlined.Edit,
                    contentDescription = "Uredi kategoriju",
                    modifier = Modifier.size(18.dp)
                )
            }

            OutlinedIconButton(
                onClick = { onDelete?.invoke() },
                enabled = onDelete != null,
                modifier = Modifier.size(40.dp),
                shape = RoundedCornerShape(12.dp),
                border = BorderStroke(1.dp, Border)
            ) {
                Icon(
                    imageVector = Icons.Outlined.Delete,
                    contentDescription = "Obriši kategoriju",
                    tint = MaterialTheme.colorScheme.error,
                    modifier = Modifier.size(18.dp)
                )
            }
        }
    }
}

@Composable
private fun CenteredContent(
    content: @Composable () -> Unit
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        contentAlignment = Alignment.Center
    ) {
        content()
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CategoryScreenPreview() {
    SevenPayTheme {
        CategoryScreen(
            state = CategoryUiState.Success(
                listOf(
                    Category(1, "Torte", "Kriške torti"),
                    Category(2, "Kolači", "Pojedinačni kolači i deserti")
                )
            ),
            onRetry = {},
            onAddCategory = { _, _ -> },
            onEditCategory = { _, _, _, onSuccess ->
                onSuccess()
            },
            onDeleteCategory = { _, onSuccess ->
                onSuccess()
            }
        )
    }
}