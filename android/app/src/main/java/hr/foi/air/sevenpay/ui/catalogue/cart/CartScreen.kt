package hr.foi.air.sevenpay.ui.catalogue.cart

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Remove
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.IconButtonDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.Dialog
import hr.foi.air.sevenpay.core.model.Cart
import hr.foi.air.sevenpay.core.model.CartItem
import hr.foi.air.sevenpay.ui.catalogue.formatPrice
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.CreamBackground
import hr.foi.air.sevenpay.ui.theme.DeactivatedRed
import hr.foi.air.sevenpay.ui.theme.LightRose
import hr.foi.air.sevenpay.ui.theme.LowStockText
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.foundation.layout.size
import hr.foi.air.sevenpay.core.model.StockShortage


@Composable
fun CartScreen(
    state: CartUiState,
    onRetry: () -> Unit,
    onCheckout: () -> Unit,
    modifier: Modifier = Modifier,
    onRemoveItem: (CartItem) -> Unit = {},
    onClearCart: () -> Unit = {},
    onChangeQuantity: (CartItem, Int) -> Unit = { _, _ -> },
    isConfirming: Boolean = false,
    stockShortages: List<StockShortage> = emptyList(),
    onDismissStockShortages: () -> Unit = {}
) {
    var showClearDialog by rememberSaveable { mutableStateOf(false) }

    Column(
        modifier = modifier
            .fillMaxSize()
            .background(CreamBackground)
            .padding(horizontal = 16.dp)
    ) {
        Spacer(Modifier.height(16.dp))

        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text(
                "Košarica",
                fontSize = 28.sp,
                fontWeight = FontWeight.Bold,
                modifier = Modifier.weight(1f)
            )

            if (state is CartUiState.Success && state.cart.items.isNotEmpty()) {
                TextButton(onClick = { showClearDialog = true }) {
                    Text(
                        "Isprazni",
                        color = DeactivatedRed,
                        fontWeight = FontWeight.SemiBold
                    )
                }
            }
        }

        Spacer(Modifier.height(16.dp))

        when (state) {
            CartUiState.Loading -> CenteredContent {
                CircularProgressIndicator(color = Raspberry)
            }

            is CartUiState.Success -> {
                Box(modifier = Modifier.weight(1f)) {
                    if (state.cart.items.isEmpty()) {
                        CenteredContent {
                            Text(
                                "Košarica je prazna.",
                                color = SecondaryText,
                                textAlign = TextAlign.Center
                            )
                        }
                    } else {
                        LazyColumn(
                            modifier = Modifier.fillMaxSize(),
                            verticalArrangement = Arrangement.spacedBy(12.dp),
                            contentPadding = PaddingValues(bottom = 16.dp)
                        ) {
                            items(state.cart.items, key = { it.articleId }) { item ->
                                CartItemCard(
                                    item = item,
                                    onRemove = { onRemoveItem(item) },
                                    onQuantityChange = { quantity -> onChangeQuantity(item, quantity) }
                                )
                            }
                        }
                    }
                }

                CartSummary(cart = state.cart)

                if (state.cart.items.isNotEmpty()) {
                    CheckoutButton(
                        onClick = onCheckout,
                        isConfirming = isConfirming
                    )
                }
            }

            is CartUiState.Error -> CenteredContent {
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Text(
                        state.message,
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
        }
    }

    val successState = state as? CartUiState.Success

    if (showClearDialog && successState != null) {
        ClearCartDialog(
            itemCount = successState.cart.items.sumOf { it.quantity },
            totalPrice = successState.cart.totalPrice,
            onConfirm = {
                showClearDialog = false
                onClearCart()
            },
            onDismiss = { showClearDialog = false }
        )
    }

    if (stockShortages.isNotEmpty()) {
        StockShortageDialog(
            items = stockShortages,
            onDismiss = onDismissStockShortages
        )
    }
}

@Composable
private fun CheckoutButton(
    onClick: () -> Unit,
    isConfirming: Boolean
) {
    Button(
        onClick = onClick,
        enabled = !isConfirming,
        modifier = Modifier
            .fillMaxWidth()
            .padding(bottom = 16.dp)
            .height(52.dp),
        shape = RoundedCornerShape(14.dp),
        colors = ButtonDefaults.buttonColors(
            containerColor = Raspberry,
            contentColor = Color.White,
            disabledContainerColor = Raspberry.copy(alpha = 0.6f),
            disabledContentColor = Color.White
        )
    ) {
        if (isConfirming) {
            CircularProgressIndicator(
                modifier = Modifier.size(24.dp),
                color = Color.White,
                strokeWidth = 2.dp
            )
        } else {
            Text(
                text = "Nastavi na naplatu",
                fontSize = 16.sp,
                fontWeight = FontWeight.SemiBold
            )
        }
    }
}
@Composable
private fun StockShortageDialog(
    items: List<StockShortage>,
    onDismiss: () -> Unit
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color.White,
        shape = RoundedCornerShape(20.dp),
        title = {
            Text(
                text = "Neki artikli nisu dostupni",
                fontSize = 20.sp,
                fontWeight = FontWeight.Bold
            )
        },
        text = {
            Column(
                modifier = Modifier
                    .heightIn(max = 300.dp)
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Text(
                    text = "Prilagodite količine artikala dostupnim zalihama.",
                    color = SecondaryText
                )

                items.forEach { item ->
                    Column {
                        Text(
                            text = item.name,
                            fontWeight = FontWeight.SemiBold,
                            fontSize = 16.sp
                        )

                        Text(
                            text = "Traženo: ${item.requested}",
                            color = SecondaryText
                        )

                        Text(
                            text = "Dostupno: ${item.available}",
                            color = Raspberry
                        )
                    }
                }
            }
        },
        confirmButton = {
            Button(
                onClick = onDismiss,
                colors = ButtonDefaults.buttonColors(
                    containerColor = Raspberry,
                    contentColor = Color.White
                )
            ) {
                Text("U redu")
            }
        }
    )
}
@Composable
private fun ClearCartDialog(
    itemCount: Int,
    totalPrice: Long,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit
) {
    Dialog(onDismissRequest = onDismiss) {
        ClearCartDialogContent(
            itemCount,
            totalPrice,
            onConfirm,
            onDismiss
        )
    }
}

@Composable
private fun ClearCartDialogContent(
    itemCount: Int,
    totalPrice: Long,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .background(Color.White, RoundedCornerShape(24.dp))
            .padding(24.dp)
    ) {
        Box(
            modifier = Modifier
                .size(48.dp)
                .background(LightRose, RoundedCornerShape(14.dp)),
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = Icons.Outlined.Delete,
                contentDescription = null,
                tint = DeactivatedRed
            )
        }

        Spacer(Modifier.height(12.dp))

        Text(
            "Isprazniti košaricu?",
            fontSize = 22.sp,
            fontWeight = FontWeight.Bold
        )

        Spacer(Modifier.height(8.dp))

        Text(
            text = buildAnnotatedString {
                append(
                    "Uklonit će se sve stavke (${articlesLabel(itemCount)}, ${formatPrice(totalPrice)}). "
                )

                withStyle(SpanStyle(color = LowStockText)) {
                    append("Kupnja se otkazuje.")
                }
            },
            fontSize = 14.sp,
            color = SecondaryText
        )

        Spacer(Modifier.height(20.dp))

        Button(
            onClick = onConfirm,
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp),
            shape = RoundedCornerShape(14.dp),
            colors = ButtonDefaults.buttonColors(
                containerColor = DeactivatedRed,
                contentColor = Color.White
            )
        ) {
            Text(
                "Isprazni košaricu",
                fontWeight = FontWeight.Bold
            )
        }

        Spacer(Modifier.height(12.dp))

        OutlinedButton(
            onClick = onDismiss,
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp),
            shape = RoundedCornerShape(14.dp),
            border = BorderStroke(1.dp, Raspberry),
            colors = ButtonDefaults.outlinedButtonColors(
                contentColor = Raspberry
            )
        ) {
            Text(
                "Odustani",
                fontWeight = FontWeight.SemiBold
            )
        }
    }
}

// Croatian plural: 1 artikl, 2 to 4 artikla, 5 or more artikala (11 to 14 are artikala).
private fun articlesLabel(count: Int): String {
    val lastTwo = count % 100
    val last = count % 10

    return when {
        lastTwo in 11..14 -> "$count artikala"
        last == 1 -> "$count artikl"
        last in 2..4 -> "$count artikla"
        else -> "$count artikala"
    }
}

@Composable
private fun CartItemCard(
    item: CartItem,
    onRemove: () -> Unit,
    onQuantityChange: (Int) -> Unit
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Column(Modifier.padding(16.dp)) {
            Row(verticalAlignment = Alignment.Top) {
                Column(Modifier.weight(1f)) {
                    Text(
                        text = item.code,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.SemiBold,
                        color = SecondaryText
                    )

                    Spacer(Modifier.height(4.dp))

                    Text(
                        text = item.name,
                        fontSize = 18.sp,
                        fontWeight = FontWeight.Bold
                    )

                    Text(
                        text = "${formatPrice(item.unitPrice)} / kom",
                        fontSize = 13.sp,
                        color = SecondaryText
                    )
                }

                IconButton(
                    onClick = onRemove,
                    modifier = Modifier
                        .size(40.dp)
                        .background(LightRose, RoundedCornerShape(12.dp))
                ) {
                    Icon(
                        imageVector = Icons.Outlined.Delete,
                        contentDescription = "Ukloni ${item.name} iz košarice",
                        tint = DeactivatedRed
                    )
                }
            }

            Spacer(Modifier.height(12.dp))

            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                QuantityStepper(
                    quantity = item.quantity,
                    onQuantityChange = onQuantityChange
                )

                Spacer(Modifier.weight(1f))

                Text(
                    text = formatPrice(item.totalPrice),
                    fontSize = 20.sp,
                    fontWeight = FontWeight.Bold
                )
            }
        }
    }
}

@Composable
private fun QuantityStepper(
    quantity: Int,
    onQuantityChange: (Int) -> Unit
) {
    Row(
        modifier = Modifier
            .background(Color.White, RoundedCornerShape(12.dp))
            .border(1.dp, Border, RoundedCornerShape(12.dp)),
        verticalAlignment = Alignment.CenterVertically
    ) {
        IconButton(
            onClick = { onQuantityChange(quantity - 1) },
            enabled = quantity > 1,
            colors = IconButtonDefaults.iconButtonColors(contentColor = Raspberry)
        ) {
            Icon(Icons.Filled.Remove, contentDescription = "Smanji količinu")
        }

        Text(
            text = quantity.toString(),
            fontSize = 16.sp,
            fontWeight = FontWeight.Bold,
            textAlign = TextAlign.Center,
            modifier = Modifier.width(32.dp)
        )

        IconButton(
            onClick = { onQuantityChange(quantity + 1) },
            colors = IconButtonDefaults.iconButtonColors(contentColor = Raspberry)
        ) {
            Icon(Icons.Filled.Add, contentDescription = "Povećaj količinu")
        }
    }
}

@Composable
private fun CartSummary(cart: Cart) {
    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(bottom = 16.dp),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Column(Modifier.padding(16.dp)) {
            if (cart.items.isNotEmpty()) {
                // The item lines scroll if the cart is long, so the total always stays visible.
                Column(
                    modifier = Modifier
                        .heightIn(max = 120.dp)
                        .verticalScroll(rememberScrollState()),
                    verticalArrangement = Arrangement.spacedBy(6.dp)
                ) {
                    cart.items.forEach { item ->
                        Row(modifier = Modifier.fillMaxWidth()) {
                            Text(
                                text = "${item.name} · ${item.quantity} kom",
                                fontSize = 14.sp,
                                color = SecondaryText,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                                modifier = Modifier.weight(1f)
                            )

                            Spacer(Modifier.width(12.dp))

                            Text(
                                text = formatPrice(item.totalPrice),
                                fontSize = 14.sp,
                                color = SecondaryText
                            )
                        }
                    }
                }

                Spacer(Modifier.height(10.dp))

                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(1.dp)
                        .background(Border)
                )

                Spacer(Modifier.height(10.dp))
            }

            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = "Ukupno",
                    fontSize = 14.sp,
                    fontWeight = FontWeight.Bold,
                    modifier = Modifier.weight(1f)
                )

                Text(
                    text = formatPrice(cart.totalPrice),
                    fontSize = 24.sp,
                    fontWeight = FontWeight.Bold
                )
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
    ) {
        content()
    }
}

private val sampleCart = Cart(
    items = listOf(
        CartItem(1, "S-001", "Čokoladna torta", 2, 450, 900),
        CartItem(2, "S-002", "Sacher kocka", 1, 380, 380)
    ),
    totalPrice = 1280
)

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenPreview() {
    SevenPayTheme {
        CartScreen(
            CartUiState.Success(sampleCart),
            onRetry = {},
            onCheckout = {}
        )
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenEmptyPreview() {
    SevenPayTheme {
        CartScreen(
            CartUiState.Success(
                Cart(items = emptyList(), totalPrice = 0)
            ),
            onRetry = {},
            onCheckout = {}
        )
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenLoadingPreview() {
    SevenPayTheme {
        CartScreen(
            CartUiState.Loading,
            onRetry = {},
            onCheckout = {}
        )
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenErrorPreview() {
    SevenPayTheme {
        CartScreen(
            CartUiState.Error(
                "Dohvat košarice nije uspio. Provjerite vezu i pokušajte ponovno."
            ),
            onRetry = {},
            onCheckout = {}
        )
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenPriceFormatPreview() {
    SevenPayTheme {
        CartScreen(
            CartUiState.Success(
                Cart(
                    items = listOf(
                        CartItem(1, "S-010", "Mala stavka", 1, 5, 5),
                        CartItem(2, "S-011", "Cijeli iznos", 3, 1000, 3000),
                        CartItem(3, "S-012", "Desetice centi", 2, 99, 198)
                    ),
                    totalPrice = 3203
                )
            ),
            onRetry = {},
            onCheckout = {}
        )
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenLargeTotalPreview() {
    SevenPayTheme {
        CartScreen(
            CartUiState.Success(
                Cart(
                    items = listOf(
                        CartItem(1, "S-020", "Velika narudžba", 10, 123456, 1234560),
                        CartItem(2, "S-021", "Mala stavka", 1, 7, 7)
                    ),
                    totalPrice = 1234567
                )
            ),
            onRetry = {},
            onCheckout = {}
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF8A7A78)
@Composable
private fun ClearCartDialogPreview() {
    SevenPayTheme {
        Box(Modifier.padding(24.dp)) {
            ClearCartDialogContent(
                itemCount = 3,
                totalPrice = 820,
                onConfirm = {},
                onDismiss = {}
            )
        }
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenStockShortagePreview() {
    SevenPayTheme {
        CartScreen(
            state = CartUiState.Success(sampleCart),
            onRetry = {},
            onCheckout = {},
            stockShortages = listOf(
                StockShortage(
                    articleId = 1,
                    name = "Čokoladna torta",
                    requested = 2,
                    available = 1
                ),
                StockShortage(
                    articleId = 2,
                    name = "Sacher kocka",
                    requested = 1,
                    available = 0
                )
            ),
            onDismissStockShortages = {}
        )
    }
}