import java.io.StringReader
import java.util.Properties

plugins {
    alias(libs.plugins.android.library)
    alias(libs.plugins.kotlin.compose)
}

// Addresses of the backend services the app connects to.
// You can set them in android/local.properties (not in git), each key on its own line,
// for example to run the app on a phone on the same network as the computer:
//   CATALOGUE_BASE_URL=http://192.168.1.10:8081/
//   ACCOUNT_BASE_URL=http://192.168.1.10:8082/
//   TRANSACTION_BASE_URL=http://192.168.1.10:8083/
// Without these keys the defaults below are used (10.0.2.2 is this computer as seen from the emulator).
// Every address must end with "/".
val localProperties = providers.fileContents(
    rootProject.layout.projectDirectory.file("local.properties")
).asText.map { text -> Properties().apply { load(StringReader(text)) } }

fun backendUrl(key: String, default: String): String {
    val url = localProperties.map { it.getProperty(key) }.orElse(default).get()
    require(url.endsWith("/")) { "$key in local.properties must end with '/': '$url'" }
    return url
}

android {
    namespace = "hr.foi.air.sevenpay.core"
    compileSdk {
        version = release(37)
    }

    defaultConfig {
        minSdk = 26

        buildConfigField("String", "CATALOGUE_BASE_URL", "\"${backendUrl("CATALOGUE_BASE_URL", "http://10.0.2.2:8081/")}\"")
        buildConfigField("String", "ACCOUNT_BASE_URL", "\"${backendUrl("ACCOUNT_BASE_URL", "http://10.0.2.2:8082/")}\"")
        buildConfigField("String", "TRANSACTION_BASE_URL", "\"${backendUrl("TRANSACTION_BASE_URL", "http://10.0.2.2:8083/")}\"")
    }
    // Debug and release builds currently use the same addresses.
    // Once the 7Pay production server is set up, give the release build its addresses here
    // (buildTypes { release { buildConfigField(...) } }).
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }
    buildFeatures {
        buildConfig = true
        compose = true
    }
}

dependencies {
    // CardInput has Compose types in its API, so modules that use core get them too.
    api(platform(libs.androidx.compose.bom))
    api(libs.androidx.compose.ui)
    implementation(libs.retrofit)
    implementation(libs.retrofit.converter.gson)
}
