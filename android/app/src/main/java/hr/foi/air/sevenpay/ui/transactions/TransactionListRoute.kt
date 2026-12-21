package hr.foi.air.sevenpay.ui.transactions

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel

@Composable
fun TransactionListRoute(
    onSalesTotalClick: () -> Unit,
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
        onSalesTotalClick = onSalesTotalClick,
        onBrowseArticlesClick = onBrowseArticlesClick
    )
}