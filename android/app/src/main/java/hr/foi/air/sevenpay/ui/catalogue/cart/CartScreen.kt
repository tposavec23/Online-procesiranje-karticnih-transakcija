package hr.foi.air.sevenpay.ui.catalogue.cart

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
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.Cart
import hr.foi.air.sevenpay.core.model.CartItem
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.CreamBackground
import hr.foi.air.sevenpay.ui.theme.DeactivatedRed
import hr.foi.air.sevenpay.ui.theme.LightRose
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme
import hr.foi.air.sevenpay.ui.catalogue.formatPrice

@Composable
fun CartScreen(
    state: CartUiState,
    onRetry: () -> Unit,
    modifier: Modifier = Modifier,
    onRemoveItem: (CartItem) -> Unit = {},
    onClearCart: () -> Unit = {}
) {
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
                TextButton(onClick = onClearCart) {
                    Text("Isprazni", color = DeactivatedRed, fontWeight = FontWeight.SemiBold)
                }
            }
        }
        Spacer(Modifier.height(16.dp))

        when (state) {
            CartUiState.Loading -> CenteredContent {
                CircularProgressIndicator(color = Raspberry)
            }

            is CartUiState.Success -> {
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
                        verticalArrangement = Arrangement.spacedBy(12.dp),
                        contentPadding = PaddingValues(bottom = 16.dp)
                    ) {
                        items(state.cart.items, key = { it.articleId }) { item ->
                            CartItemCard(
                                item = item,
                                onRemove = { onRemoveItem(item) }
                            )
                        }
                    }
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
                        colors = ButtonDefaults.buttonColors(containerColor = Raspberry)
                    ) {
                        Text("Pokušaj ponovno")
                    }
                }
            }
        }
    }
}

@Composable
private fun CartItemCard(item: CartItem, onRemove: () -> Unit) {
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
                    Spacer(Modifier.height(4.dp))
                    Text(
                        text = "Količina: ${item.quantity}",
                        fontSize = 14.sp,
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

            Spacer(Modifier.height(8.dp))

            Text(
                text = formatPrice(item.totalPrice),
                fontSize = 20.sp,
                fontWeight = FontWeight.Bold,
                textAlign = TextAlign.End,
                modifier = Modifier.fillMaxWidth()
            )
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
        CartScreen(CartUiState.Success(sampleCart), onRetry = {})
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenEmptyPreview() {
    SevenPayTheme {
        CartScreen(CartUiState.Success(Cart(items = emptyList(), totalPrice = 0)), onRetry = {})
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenLoadingPreview() {
    SevenPayTheme {
        CartScreen(CartUiState.Loading, onRetry = {})
    }
}

@Preview(showBackground = true, heightDp = 800)
@Composable
private fun CartScreenErrorPreview() {
    SevenPayTheme {
        CartScreen(
            CartUiState.Error("Dohvat košarice nije uspio. Provjerite vezu i pokušajte ponovno."),
            onRetry = {}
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
            onRetry = {}
        )
    }
}