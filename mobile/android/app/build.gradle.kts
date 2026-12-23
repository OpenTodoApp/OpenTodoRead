import java.util.Properties
import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    // Kotlin is built into the Android Gradle Plugin from 9.0; no kotlin-android plugin.
    id("com.android.application")
}

// The release version comes from the tag (OTR_VERSION=0.2.0 in CI); local builds say "dev".
val appVersion: String = (System.getenv("OTR_VERSION") ?: "0.0.0-dev").removePrefix("v")
val versionParts = Regex("""^(\d+)\.(\d+)\.(\d+)""").find(appVersion)?.destructured?.toList()?.map { it.toInt() } ?: listOf(0, 0, 0)

// The release key, only in CI on a tag (release.yml, job "android"): keystore.properties is written there and deleted
// after the build. Never committed (.gitignore). Without it the release build is unsigned.
val keystoreProps = Properties().apply {
    val f = rootProject.file("keystore.properties")
    if (f.exists()) f.inputStream().use { load(it) }
}

android {
    namespace = "app.opentodo.read"
    compileSdk = 36
    buildToolsVersion = "36.0.0"

    defaultConfig {
        applicationId = "app.opentodo.read"
        minSdk = 26
        targetSdk = 36
        versionCode = (versionParts[0] * 10000 + versionParts[1] * 100 + versionParts[2]).coerceAtLeast(1)
        versionName = appVersion
    }

    signingConfigs {
        if (keystoreProps.getProperty("storeFile") != null) {
            create("release") {
                storeFile = rootProject.file(keystoreProps.getProperty("storeFile"))
                storePassword = keystoreProps.getProperty("storePassword")
                keyAlias = keystoreProps.getProperty("keyAlias")
                keyPassword = keystoreProps.getProperty("keyPassword")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"))
            signingConfigs.findByName("release")?.let { signingConfig = it }
            vcsInfo.include = false
        }
        debug {
            // Side by side with the release app.
            applicationIdSuffix = ".debug"
            versionNameSuffix = "-debug"
        }
    }

    // No dependency block and no commit file in the APK, as OpenTodo's (F-Droid, reproducible builds).
    dependenciesInfo {
        includeInApk = false
        includeInBundle = false
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    lint {
        warningsAsErrors = false
        abortOnError = true
        disable += setOf("GradleDependency", "OldTargetApi")
        error += setOf("ContentDescription", "ClickableViewAccessibility", "LabelFor", "KeyboardInaccessibleWidget")
    }
    testOptions { unitTests.isReturnDefaultValues = true }
}

kotlin { compilerOptions { jvmTarget.set(JvmTarget.JVM_17) } }

dependencies {
    // The platform and AndroidX only, no third-party code (as OpenTodo's shells: no network calls of their own).
    // androidx.activity: the Back dispatcher, which predictive back on Android 16 needs.
    implementation("androidx.activity:activity:1.10.1")
    // androidx.webkit: the bridge's web message listener, which only the server's own origin reaches.
    implementation("androidx.webkit:webkit:1.18.0")
    testImplementation("junit:junit:4.13.2")
    // The platform's org.json is a stub in unit tests; the real one reads the bridge's messages there.
    testImplementation("org.json:json:20240303")
}
