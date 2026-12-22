package hr.foi.air.sevenpay.ui.transactions.list

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel

@Composable
fun TransactionListRoute(
    onSalesTotalClick: () -> Unit,
    onTransactionClick: (String) -> Unit,
    onBrowseArticlesClick: () -> Unit,
    viewModel: TransactionListViewModel = viewModel(factory = TransactionListViewModel.Factory)
) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    // Loaded on every opening, so a new charge is shown.
    LaunchedEffect(viewModel) {
        viewModel.load()
    }

    TransactionListScreen(
        state = state,
        onRetry = viewModel::load,
        onTransactionClick = onTransactionClick,
        onSalesTotalClick = onSalesTotalClick,
        onBrowseArticlesClick = onBrowseArticlesClick
    )
}