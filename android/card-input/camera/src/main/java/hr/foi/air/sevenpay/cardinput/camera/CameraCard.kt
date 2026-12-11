package hr.foi.air.sevenpay.cardinput.camera

import android.Manifest
import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.provider.Settings
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.camera.compose.CameraXViewfinder
import androidx.camera.viewfinder.core.ImplementationMode
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.content.ContextCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.LocalLifecycleOwner
import hr.foi.air.sevenpay.cardinput.ui.CardForm
import hr.foi.air.sevenpay.core.model.Card
import kotlinx.coroutines.CancellationException

// Width to height of a payment card, so the camera view has the shape of the card it looks for.
private const val CARD_ASPECT_RATIO = 1.586f

@Composable
internal fun CameraCard(modifier: Modifier, onCardChange: (Card?) -> Unit) {
    val context = LocalContext.current
    var hasPermission by remember { mutableStateOf(context.hasCameraPermission()) }
    var isPermanentlyDenied by remember { mutableStateOf(false) }
    val permissionLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        hasPermission = granted
        // After a second denial Android no longer shows the dialog, so only the app settings can grant it.
        isPermanentlyDenied = !granted &&
            context.findActivity()?.shouldShowRequestPermissionRationale(Manifest.permission.CAMERA) != true
    }
    // The permission can be granted in the app settings, so it is checked again whenever the screen comes back.
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        hasPermission = context.hasCameraPermission()
    }

    if (hasPermission) {
        CardScan(modifier = modifier, onCardChange = onCardChange)
    } else {
        PermissionRequest(
            isPermanentlyDenied = isPermanentlyDenied,
            onAllow = { permissionLauncher.launch(Manifest.permission.CAMERA) },
            onOpenSettings = {
                val uri = Uri.fromParts("package", context.packageName, null)
                context.startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, uri))
            },
            modifier = modifier
        )
    }
}

@Composable
private fun CardScan(modifier: Modifier, onCardChange: (Card?) -> Unit) {
    var scannedCard by remember { mutableStateOf<Card?>(null) }
    val card = scannedCard

    if (card == null) {
        Scanning(onCardFound = { scannedCard = it }, modifier = modifier)
    } else {
        Confirmation(
            scannedCard = card,
            onCardChange = onCardChange,
            onScanAgain = {
                scannedCard = null
                onCardChange(null)
            },
            modifier = modifier
        )
    }
}

@Composable
private fun Scanning(onCardFound: (Card) -> Unit, modifier: Modifier) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val scanner = remember { CardScanner() }
    var isUnavailable by remember { mutableStateOf(false) }

    LaunchedEffect(lifecycleOwner) {
        try {
            onCardFound(scanner.scan(context, lifecycleOwner))
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            isUnavailable = true
        }
    }

    Column(modifier = modifier) {
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .aspectRatio(CARD_ASPECT_RATIO)
                .clip(RoundedCornerShape(16.dp))
                .background(MaterialTheme.colorScheme.onSurface)
        ) {
            scanner.surfaceRequest?.let { request ->
                // EMBEDDED draws the camera like any other view, so the rounded clip also applies to it.
                CameraXViewfinder(
                    surfaceRequest = request,
                    modifier = Modifier.fillMaxSize(),
                    implementationMode = ImplementationMode.EMBEDDED
                )
            }
        }
        Spacer(Modifier.height(12.dp))
        Text(
            if (isUnavailable) {
                "Kamera nije dostupna. Unesi karticu ručno."
            } else {
                "Usmjeri kameru na stranu kartice s brojem."
            },
            fontSize = 14.sp,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.align(Alignment.CenterHorizontally)
        )
    }
}

// Only a confirmed card is passed on, so the payment button stays disabled until then and again after any edit.
@Composable
private fun Confirmation(
    scannedCard: Card,
    onCardChange: (Card?) -> Unit,
    onScanAgain: () -> Unit,
    modifier: Modifier
) {
    var card by remember { mutableStateOf<Card?>(scannedCard) }
    var isConfirmed by remember { mutableStateOf(false) }

    Column(modifier = modifier, horizontalAlignment = Alignment.CenterHorizontally) {
        CardForm(
            onCardChange = { edited ->
                card = edited
                if (isConfirmed) {
                    isConfirmed = false
                    onCardChange(null)
                }
            },
            initialCard = scannedCard,
            modifier = Modifier.fillMaxWidth()
        )
        Spacer(Modifier.height(12.dp))
        Button(
            onClick = {
                isConfirmed = true
                onCardChange(card)
            },
            enabled = card != null && !isConfirmed,
            shape = RoundedCornerShape(14.dp),
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp)
        ) {
            Text(if (isConfirmed) "Potvrđeno" else "Potvrdi", fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
        }
        TextButton(onClick = onScanAgain) {
            Text("Skeniraj ponovno", fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
        }
    }
}

@Composable
private fun PermissionRequest(
    isPermanentlyDenied: Boolean,
    onAllow: () -> Unit,
    onOpenSettings: () -> Unit,
    modifier: Modifier
) {
    Column(modifier = modifier, horizontalAlignment = Alignment.CenterHorizontally) {
        Text(
            if (isPermanentlyDenied) {
                "Pristup kameri nije dopušten. Dopusti ga u postavkama aplikacije ili karticu unesi ručno."
            } else {
                "Za skeniranje kartice potreban je pristup kameri. Slika kartice se ne sprema."
            },
            fontSize = 14.sp,
            color = MaterialTheme.colorScheme.onSurface
        )
        Spacer(Modifier.height(12.dp))
        Button(
            onClick = if (isPermanentlyDenied) onOpenSettings else onAllow,
            shape = RoundedCornerShape(14.dp),
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp)
        ) {
            Text(
                if (isPermanentlyDenied) "Otvori postavke" else "Dopusti pristup kameri",
                fontSize = 16.sp,
                fontWeight = FontWeight.SemiBold
            )
        }
    }
}

private fun Context.hasCameraPermission(): Boolean =
    ContextCompat.checkSelfPermission(this, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED

private tailrec fun Context.findActivity(): Activity? = when (this) {
    is Activity -> this
    is ContextWrapper -> baseContext.findActivity()
    else -> null
}
