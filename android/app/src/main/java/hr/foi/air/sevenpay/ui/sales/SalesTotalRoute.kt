package hr.foi.air.sevenpay.ui.sales

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel

@Composable
fun SalesTotalRoute(
    onBack: () -> Unit,
    viewModel: SalesTotalViewModel = viewModel(factory = SalesTotalViewModel.Factory)
) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    // Runs every time the screen opens, so a sale made since the last visit is counted.
    LaunchedEffect(viewModel) {
        viewModel.refresh()
    }

    SalesTotalScreen(
        state = state,
        onBack = onBack,
        onFromChange = viewModel::setFrom,
        onPeriodSelect = viewModel::selectPeriod,
        onToChange = viewModel::setTo,
        onRetry = viewModel::load
    )
}