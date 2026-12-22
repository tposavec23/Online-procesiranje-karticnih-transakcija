package hr.foi.air.sevenpay.ui.transactions.detail

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel

@Composable
fun TransactionDetailsRoute(
    transactionId: String,
    onBack: () -> Unit,
    viewModel: TransactionDetailsViewModel = viewModel(factory = TransactionDetailsViewModel.Factory)
) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    LaunchedEffect(transactionId) {
        viewModel.load(transactionId)
    }

    TransactionDetailsScreen(
        state = state,
        onBack = onBack,
        onRetry = { viewModel.load(transactionId) }
    )
}