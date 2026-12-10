package hr.foi.air.sevenpay.cardinput.camera

import android.content.Context
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.Preview
import androidx.camera.core.SessionConfig
import androidx.camera.core.SurfaceRequest
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.lifecycle.awaitInstance
import androidx.camera.mlkit.vision.MlKitAnalyzer
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.core.content.ContextCompat
import androidx.lifecycle.LifecycleOwner
import com.google.mlkit.vision.text.TextRecognition
import com.google.mlkit.vision.text.latin.TextRecognizerOptions
import hr.foi.air.sevenpay.core.model.Card
import kotlinx.coroutines.CompletableDeferred

// Frames are only analysed in memory, there is no ImageCapture, so a picture of the card is never saved.
internal class CardScanner {
    var surfaceRequest by mutableStateOf<SurfaceRequest?>(null)
        private set

    suspend fun scan(context: Context, lifecycleOwner: LifecycleOwner): Card {
        val cameraProvider = ProcessCameraProvider.awaitInstance(context)
        val foundCard = CompletableDeferred<Card>()
        val mainExecutor = ContextCompat.getMainExecutor(context)
        val recognizer = TextRecognition.getClient(TextRecognizerOptions.DEFAULT_OPTIONS)
        val preview = Preview.Builder().build().apply {
            setSurfaceProvider { request -> surfaceRequest = request }
        }
        val analysis = ImageAnalysis.Builder().build().apply {
            val analyzer = MlKitAnalyzer(listOf(recognizer), ImageAnalysis.COORDINATE_SYSTEM_ORIGINAL, mainExecutor) { result ->
                result.getValue(recognizer)?.let { parseCard(it.text) }?.let(foundCard::complete)
            }
            setAnalyzer(mainExecutor, analyzer)
        }
        val sessionConfig = SessionConfig(listOf(preview, analysis))
        try {
            cameraProvider.bindToLifecycle(lifecycleOwner, CameraSelector.DEFAULT_BACK_CAMERA, sessionConfig)
            return foundCard.await()
        } finally {
            cameraProvider.unbind(sessionConfig)
            recognizer.close()
        }
    }
}
