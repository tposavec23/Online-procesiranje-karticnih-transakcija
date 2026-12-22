package hr.foi.air.sevenpay.ui.catalogue.list

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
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
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.outlined.FilterList
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.IconButtonDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedIconButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.Article
import hr.foi.air.sevenpay.core.model.ArticleFilter
import hr.foi.air.sevenpay.core.model.Category
import hr.foi.air.sevenpay.ui.catalogue.sampleArticles
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.CreamBackground
import hr.foi.air.sevenpay.ui.theme.LightRose
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme

// The server refuses search terms longer than 100 characters.
private const val MAX_QUERY_LENGTH = 100

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CatalogueScreen(
    state: CatalogueUiState,
    onArticleClick: (Article) -> Unit,
    onRetry: () -> Unit,
    onLoadMore: () -> Unit,
    modifier: Modifier = Modifier,
    onAddToCart: (Article) -> Unit = {},
    initialQuery: String = "",
    onQueryChange: (String) -> Unit = {},
    onClearQuery: () -> Unit = {},
    showAddToCart: Boolean = true,
    categoriesState: CatalogueCategoriesUiState =
        CatalogueCategoriesUiState.Success(emptyList()),
    onCategorySelected: (Int?) -> Unit = {},
    onRetryCategories: () -> Unit = {},
    filter: ArticleFilter = ArticleFilter(),
    onApplyFilter: (ArticleFilter) -> Unit = {},
    onClearFilter: () -> Unit = {}
) {
    // The text is kept here so typing stays smooth. The view model only gets the search term.
    var queryText by rememberSaveable { mutableStateOf(initialQuery) }
    var showFilters by rememberSaveable { mutableStateOf(false) }
    val focusManager = LocalFocusManager.current

    val clearQuery = {
        queryText = ""
        onClearQuery()
    }

    Column(
        modifier = modifier
            .fillMaxSize()
            .background(CreamBackground)
            .padding(horizontal = 16.dp)
    ) {
        Spacer(Modifier.height(16.dp))
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text("Artikli", fontSize = 28.sp, fontWeight = FontWeight.Bold)

            IconButton(
                onClick = onRetry,
                enabled = state != CatalogueUiState.Loading
            ) {
                Icon(
                    imageVector = Icons.Filled.Refresh,
                    contentDescription = "Osvježi artikle",
                    tint = Raspberry
                )
            }
        }
        Spacer(Modifier.height(16.dp))

        Row(verticalAlignment = Alignment.CenterVertically) {
            SearchField(
                text = queryText,
                onTextChange = { value ->
                    val limited = value.take(MAX_QUERY_LENGTH)
                    queryText = limited
                    onQueryChange(limited)
                },
                onClear = clearQuery,
                modifier = Modifier.weight(1f)
            )
            Spacer(Modifier.width(8.dp))
            FilterButton(
                isActive = filter.hasPriceOrStock,
                onClick = {
                    focusManager.clearFocus()
                    showFilters = true
                }
            )
        }

        Spacer(Modifier.height(12.dp))

        when (categoriesState) {
            CatalogueCategoriesUiState.Loading -> {
                CategoryFilterRow(
                    categories = emptyList(),
                    selectedCategoryId = filter.categoryId,
                    onCategorySelected = onCategorySelected
                )

                CircularProgressIndicator(
                    modifier = Modifier
                        .align(Alignment.CenterHorizontally)
                        .size(24.dp),
                    color = Raspberry
                )
            }

            is CatalogueCategoriesUiState.Success -> {
                CategoryFilterRow(
                    categories = categoriesState.categories,
                    selectedCategoryId = filter.categoryId,
                    onCategorySelected = onCategorySelected
                )
            }

            is CatalogueCategoriesUiState.Error -> {
                CategoryFilterRow(
                    categories = emptyList(),
                    selectedCategoryId = filter.categoryId,
                    onCategorySelected = onCategorySelected
                )

                Column(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalAlignment = Alignment.CenterHorizontally
                ) {
                    Text(
                        categoriesState.message,
                        color = MaterialTheme.colorScheme.error,
                        fontSize = 14.sp,
                        textAlign = TextAlign.Center
                    )
                    OutlinedButton(
                        onClick = onRetryCategories,
                        border = BorderStroke(1.dp, Raspberry),
                        colors = ButtonDefaults.outlinedButtonColors(
                            contentColor = Raspberry
                        )
                    ) {
                        Text("Ponovno učitaj kategorije")
                    }
                }
            }
        }

        Spacer(Modifier.height(12.dp))

        when (state) {
            CatalogueUiState.Loading -> CenteredContent {
                CircularProgressIndicator(color = Raspberry)
            }

            CatalogueUiState.Empty -> CenteredContent {
                Text(
                    text = if (filter.categoryId != null) {
                        "U odabranoj kategoriji nema artikala."
                    } else {
                        "Trenutno nema dostupnih artikala."
                    },
                    color = SecondaryText,
                    textAlign = TextAlign.Center
                )
            }

            is CatalogueUiState.NoResults -> NoResultsContent(
                query = state.query,
                hasFilter = filter.hasPriceOrStock,
                onClearQuery = clearQuery,
                onClearFilter = onClearFilter
            )

            is CatalogueUiState.Error -> CenteredContent {
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Text(
                        state.message,
                        color = MaterialTheme.colorScheme.error,
                        textAlign = TextAlign.Center
                    )
                    Spacer(Modifier.height(12.dp))
                    Button(
                        onClick = onRetry,
                        colors = ButtonDefaults.buttonColors(containerColor = Raspberry)
                    ) {
                        Text("Pokušaj ponovno")
                    }
                }
            }

            is CatalogueUiState.Success -> {
                Text(
                    "Prikazano artikala: ${state.articles.size}",
                    fontSize = 14.sp,
                    color = SecondaryText
                )
                Spacer(Modifier.height(8.dp))
                PullToRefreshBox(
                    isRefreshing = false,
                    onRefresh = onRetry,
                    modifier = Modifier.fillMaxSize()
                ) {
                    LazyColumn(
                        verticalArrangement = Arrangement.spacedBy(12.dp),
                        contentPadding = PaddingValues(bottom = 16.dp)
                    ) {
                        items(state.articles, key = { it.id }) { article ->
                            ArticleCard(
                                article = article,
                                onClick = {
                                    focusManager.clearFocus()
                                    onArticleClick(article)
                                },
                                onAddToCart = { onAddToCart(article) },
                                showAddToCart = showAddToCart
                            )
                        }
                        if (state.hasMore) {
                            item {
                                LoadMoreFooter(
                                    isLoading = state.isLoadingMore,
                                    failed = state.loadMoreFailed,
                                    onClick = onLoadMore
                                )
                            }
                        }
                    }
                }
            }
        }
    }

    if (showFilters) {
        ArticleFilterSheet(
            filter = filter,
            onApply = { newFilter ->
                onApplyFilter(newFilter)
                showFilters = false
            },
            onClear = {
                onClearFilter()
                showFilters = false
            },
            onDismiss = { showFilters = false }
        )
    }
}

@Composable
private fun SearchField(
    text: String,
    onTextChange: (String) -> Unit,
    onClear: () -> Unit,
    modifier: Modifier = Modifier
) {
    val focusManager = LocalFocusManager.current

    OutlinedTextField(
        value = text,
        onValueChange = onTextChange,
        modifier = modifier,
        placeholder = { Text("Pretraži po nazivu ili šifri", color = SecondaryText) },
        leadingIcon = {
            Icon(Icons.Outlined.Search, contentDescription = null, tint = SecondaryText)
        },
        trailingIcon = {
            if (text.isNotEmpty()) {
                IconButton(onClick = onClear) {
                    Icon(Icons.Filled.Close, contentDescription = "Obriši pretragu")
                }
            }
        },
        singleLine = true,
        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
        // The search runs while typing, so the keyboard action only closes the keyboard.
        keyboardActions = KeyboardActions(onSearch = { focusManager.clearFocus() }),
        shape = RoundedCornerShape(14.dp),
        colors = OutlinedTextFieldDefaults.colors(
            focusedContainerColor = Color.White,
            unfocusedContainerColor = Color.White,
            focusedBorderColor = Raspberry,
            unfocusedBorderColor = Border
        )
    )
}

@Composable
private fun FilterButton(isActive: Boolean, onClick: () -> Unit) {
    OutlinedIconButton(
        onClick = onClick,
        modifier = Modifier.size(56.dp),
        shape = RoundedCornerShape(14.dp),
        border = BorderStroke(1.dp, if (isActive) Raspberry else Border),
        colors = IconButtonDefaults.outlinedIconButtonColors(containerColor = Color.White)
    ) {
        Icon(
            imageVector = Icons.Outlined.FilterList,
            contentDescription = "Filteri",
            tint = if (isActive) Raspberry else SecondaryText
        )
    }
}

@Composable
private fun NoResultsContent(
    query: String,
    hasFilter: Boolean,
    onClearQuery: () -> Unit,
    onClearFilter: () -> Unit
) {
    val message = when {
        !hasFilter -> "Nijedan artikl ne odgovara upitu „$query”. Provjeri naziv ili šifru."
        query.isEmpty() -> "Nijedan artikl ne odgovara odabranim filterima."
        else -> "Nijedan artikl ne odgovara pretrazi i odabranim filterima."
    }

    CenteredContent {
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            Box(
                modifier = Modifier
                    .size(56.dp)
                    .background(LightRose, RoundedCornerShape(16.dp)),
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = Icons.Outlined.Search,
                    contentDescription = null,
                    tint = Raspberry
                )
            }
            Spacer(Modifier.height(16.dp))
            Text("Nema rezultata", fontSize = 20.sp, fontWeight = FontWeight.Bold)
            Spacer(Modifier.height(8.dp))
            Text(
                text = message,
                fontSize = 14.sp,
                color = SecondaryText,
                textAlign = TextAlign.Center
            )
            Spacer(Modifier.height(20.dp))
            if (query.isNotEmpty()) {
                ClearButton("Očisti pretragu", onClearQuery)
            }
            if (query.isNotEmpty() && hasFilter) {
                Spacer(Modifier.height(8.dp))
            }
            if (hasFilter) {
                ClearButton("Očisti filtre", onClearFilter)
            }
        }
    }
}

@Composable
private fun ClearButton(text: String, onClick: () -> Unit) {
    OutlinedButton(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(14.dp),
        border = BorderStroke(1.dp, Raspberry),
        colors = ButtonDefaults.outlinedButtonColors(contentColor = Raspberry)
    ) {
        Text(text, fontWeight = FontWeight.SemiBold)
    }
}

@Composable
private fun LoadMoreFooter(
    isLoading: Boolean,
    failed: Boolean,
    onClick: () -> Unit
) {
    Column(
        modifier = Modifier.fillMaxWidth(),
        horizontalAlignment = Alignment.CenterHorizontally
    ) {
        if (failed) {
            Text(
                "Dohvat sljedećih artikala nije uspio.",
                color = MaterialTheme.colorScheme.error,
                textAlign = TextAlign.Center
            )
            Spacer(Modifier.height(8.dp))
        }
        if (isLoading) {
            CircularProgressIndicator(color = Raspberry)
        } else {
            Button(
                onClick = onClick,
                colors = ButtonDefaults.buttonColors(containerColor = Raspberry)
            ) {
                Text("Prikaži više")
            }
        }
    }
}

@Composable
private fun CenteredContent(content: @Composable () -> Unit) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        contentAlignment = Alignment.Center
    ) { content() }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CatalogueScreenPreview() {
    SevenPayTheme {
        CatalogueScreen(CatalogueUiState.Success(sampleArticles, hasMore = true), {}, {}, {})
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CatalogueScreenSearchPreview() {
    SevenPayTheme {
        CatalogueScreen(
            state = CatalogueUiState.Success(sampleArticles.take(1)),
            onArticleClick = {},
            onRetry = {},
            onLoadMore = {},
            initialQuery = "torta"
        )
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CatalogueScreenNoResultsPreview() {
    SevenPayTheme {
        CatalogueScreen(
            state = CatalogueUiState.NoResults("Spajalica"),
            onArticleClick = {},
            onRetry = {},
            onLoadMore = {},
            initialQuery = "Spajalica"
        )
    }
}

@Preview(showBackground = true)
@Composable
private fun CatalogueScreenEmptyPreview() {
    SevenPayTheme {
        CatalogueScreen(CatalogueUiState.Empty, {}, {}, {})
    }
}

@Preview(showBackground = true)
@Composable
private fun CatalogueScreenErrorPreview() {
    SevenPayTheme {
        CatalogueScreen(CatalogueUiState.Error("Dohvat artikala nije uspio."), {}, {}, {})
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CatalogueScreenAdminPreview() {
    SevenPayTheme {
        CatalogueScreen(
            state = CatalogueUiState.Success(sampleArticles),
            onArticleClick = {},
            onRetry = {},
            onLoadMore = {},
            showAddToCart = false
        )
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CatalogueScreenCategoriesPreview() {
    SevenPayTheme {
        CatalogueScreen(
            state = CatalogueUiState.Success(sampleArticles),
            onArticleClick = {},
            onRetry = {},
            onLoadMore = {},
            categoriesState = CatalogueCategoriesUiState.Success(
                listOf(
                    Category(1, "Torte", ""),
                    Category(2, "Kolači", ""),
                    Category(3, "Peciva", ""),
                    Category(4, "Pića", "")
                )
            ),
            filter = ArticleFilter(categoryId = 1)
        )
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CatalogueScreenEmptyCategoryPreview() {
    SevenPayTheme {
        CatalogueScreen(
            state = CatalogueUiState.Empty,
            onArticleClick = {},
            onRetry = {},
            onLoadMore = {},
            categoriesState = CatalogueCategoriesUiState.Success(
                listOf(
                    Category(1, "Torte", ""),
                    Category(2, "Kolači", ""),
                    Category(3, "Peciva", "")
                )
            ),
            filter = ArticleFilter(categoryId = 3)
        )
    }
}