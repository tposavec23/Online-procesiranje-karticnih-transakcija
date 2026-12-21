package hr.foi.air.sevenpay.ui.sales

import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel

@Composable
fun SalesTotalRoute(
    viewModel: SalesTotalViewModel = viewModel(factory = SalesTotalViewModel.Factory)
) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    SalesTotalScreen(
        state = state,
        onFromChange = viewModel::setFrom,
        onPeriodSelect = viewModel::selectPeriod,
        onToChange = viewModel::setTo,
        onRetry = viewModel::load
    )
}