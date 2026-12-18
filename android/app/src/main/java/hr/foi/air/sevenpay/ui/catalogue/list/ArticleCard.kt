package hr.foi.air.sevenpay.ui.catalogue.list

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.FilledIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButtonDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import hr.foi.air.sevenpay.core.model.Article
import hr.foi.air.sevenpay.ui.catalogue.StockChip
import hr.foi.air.sevenpay.ui.catalogue.formatPrice
import hr.foi.air.sevenpay.ui.catalogue.sampleArticles
import hr.foi.air.sevenpay.ui.theme.Border
import hr.foi.air.sevenpay.ui.theme.Raspberry
import hr.foi.air.sevenpay.ui.theme.SecondaryText
import hr.foi.air.sevenpay.ui.theme.SevenPayTheme

@Composable
fun ArticleCard(
    article: Article,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    onAddToCart: () -> Unit = {},
    showAddToCart: Boolean = true
) {
    Card(
        onClick = onClick,
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White),
        border = BorderStroke(1.dp, Border)
    ) {
        Column(Modifier.padding(16.dp)) {
            Text(
                text = article.code,
                fontSize = 12.sp,
                fontWeight = FontWeight.SemiBold,
                color = SecondaryText
            )
            Spacer(Modifier.height(4.dp))
            Text(
                text = article.name,
                fontSize = 18.sp,
                fontWeight = FontWeight.Bold
            )
            Text(
                text = article.description,
                fontSize = 14.sp,
                color = SecondaryText
            )
            Spacer(Modifier.height(12.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    text = formatPrice(article.price),
                    fontSize = 20.sp,
                    fontWeight = FontWeight.Bold
                )
                Spacer(Modifier.width(12.dp))
                StockChip(article.availableQuantity)

                if (showAddToCart) {
                    Spacer(Modifier.weight(1f))
                    FilledIconButton(
                        onClick = onAddToCart,
                        enabled = article.availableQuantity > 0,
                        modifier = Modifier.size(52.dp),
                        shape = RoundedCornerShape(14.dp),
                        colors = IconButtonDefaults.filledIconButtonColors(
                            containerColor = Raspberry,
                            contentColor = Color.White,
                            disabledContainerColor = Border,
                            disabledContentColor = SecondaryText
                        )
                    ) {
                        Icon(
                            Icons.Filled.Add,
                            contentDescription = "Dodaj u košaricu"
                        )
                    }
                }
            }
        }
    }
}

@Preview(showBackground = true)
@Composable
private fun ArticleCardPreview() {
    SevenPayTheme {
        ArticleCard(
            article = sampleArticles.first(),
            onClick = {}
        )
    }
}

@Preview(showBackground = true)
@Composable
private fun ArticleCardUnavailablePreview() {
    SevenPayTheme {
        ArticleCard(
            article = sampleArticles[2],
            onClick = {}
        )
    }
}

@Preview(showBackground = true)
@Composable
private fun ArticleCardAdminPreview() {
    SevenPayTheme {
        ArticleCard(
            article = sampleArticles.first(),
            onClick = {},
            showAddToCart = false
        )
    }
}