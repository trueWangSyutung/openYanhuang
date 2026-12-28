package com.yanhuang.sdk.demo

import android.app.Application
import com.yanhuang.sdk.demo.data.DemoRepository

class DemoApplication : Application() {
    lateinit var repository: DemoRepository
        private set

    override fun onCreate() {
        super.onCreate()
        repository = DemoRepository(applicationContext)
    }
}
