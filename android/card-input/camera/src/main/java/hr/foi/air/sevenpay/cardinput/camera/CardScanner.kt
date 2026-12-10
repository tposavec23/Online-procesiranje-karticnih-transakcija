package hr.foi.air.sevenpay.cardinput.camera

import android.content.Context
import androidx.camera.core.CameraSelector
import androidx.camera.core.Preview
import androidx.camera.core.SessionConfig
import androidx.camera.core.SurfaceRequest
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.lifecycle.awaitInstance
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.LifecycleOwner
import kotlinx.coroutines.awaitCancellation

internal class CardScanner {
    var surfaceRequest by mutableStateOf<SurfaceRequest?>(null)
        private set

    suspend fun show(context: Context, lifecycleOwner: LifecycleOwner): Nothing {
        val cameraProvider = ProcessCameraProvider.awaitInstance(context)
        val preview = Preview.Builder().build().apply {
            setSurfaceProvider { request -> surfaceRequest = request }
        }
        val sessionConfig = SessionConfig(listOf(preview))
        try {
            cameraProvider.bindToLifecycle(lifecycleOwner, CameraSelector.DEFAULT_BACK_CAMERA, sessionConfig)
            awaitCancellation()
        } finally {
            cameraProvider.unbind(sessionConfig)
        }
    }
}
