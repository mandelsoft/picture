// The GoLand (IntelliJ platform) plugin of picture: a split editor with the
// rendered picture, its errors and the navigation of the web editor. The
// renderer is the WebAssembly module of the browser version: build it
// first in the root of the module (make web).
import org.jetbrains.intellij.platform.gradle.IntelliJPlatformType

plugins {
    id("java")
    id("org.jetbrains.intellij.platform") version "2.20.1"
}

group = "org.mandelsoft.picture"
version = "0.1.0"

repositories {
    mavenCentral()
    intellijPlatform {
        defaultRepositories()
    }
}

java {
    toolchain {
        languageVersion = JavaLanguageVersion.of(21)
    }
}

dependencies {
    intellijPlatform {
        val local = providers.gradleProperty("localPlatform").orNull
        if (local != null && local.isNotBlank() && file(local).isDirectory) {
            local(local)
        } else {
            create(IntelliJPlatformType.GoLand, providers.gradleProperty("platformVersion").get())
        }
    }
}

intellijPlatform {
    buildSearchableOptions = false
    pluginConfiguration {
        ideaVersion {
            sinceBuild = "251"
        }
    }
}

// the renderer of the browser version (make web) and its runtime
val module = layout.projectDirectory.dir("../..")
tasks.processResources {
    from(listOf(module.file("gen/web/dist/picture.wasm.js"), module.file("gen/web/dist/wasm_exec.js"), module.file("web/picture.js"), module.file("gen/web/doc.html"))) {
        into("picture-preview")
    }
    // the help index (make web) for the documentation of words
    from(module.file("gen/web/dist/help.json")) {
        into("picture-help")
    }
    doFirst {
        if (!module.file("gen/web/dist/picture.wasm.js").asFile.exists() || !module.file("gen/web/dist/help.json").asFile.exists()) {
            throw GradleException("the renderer is not built: run make web in the root of the module")
        }
    }
}
