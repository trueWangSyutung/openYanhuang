package com.yanhuang.sdk.demo.ui

import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.ShoppingCart
import androidx.compose.material.icons.automirrored.filled.List
import androidx.compose.material3.Icon
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import androidx.navigation.NavType
import com.yanhuang.sdk.demo.DemoViewModel
import com.yanhuang.sdk.demo.ui.cart.CartScreen
import com.yanhuang.sdk.demo.ui.home.HomeScreen
import com.yanhuang.sdk.demo.ui.product.ProductDetailScreen
import com.yanhuang.sdk.demo.ui.products.ProductsScreen
import com.yanhuang.sdk.demo.ui.profile.ProfileScreen

private data class NavItem(val route: String, val label: String, val icon: ImageVector)

@Composable
fun DemoApp(viewModel: DemoViewModel) {
    val navController = rememberNavController()
    val items = listOf(
        NavItem(Routes.HOME, "首页", Icons.Filled.Home),
        NavItem(Routes.PRODUCTS, "商品", Icons.AutoMirrored.Filled.List),
        NavItem(Routes.CART, "购物车", Icons.Filled.ShoppingCart),
        NavItem(Routes.PROFILE, "我的", Icons.Filled.Person),
    )
    val backStackEntry by navController.currentBackStackEntryAsState()
    val currentRoute = backStackEntry?.destination?.route

    Scaffold(
        bottomBar = {
            NavigationBar {
                items.forEach { item ->
                    NavigationBarItem(
                        selected = currentRoute == item.route,
                        onClick = {
                            navController.navigate(item.route) {
                                popUpTo(navController.graph.findStartDestination().id) { saveState = true }
                                launchSingleTop = true
                                restoreState = true
                            }
                        },
                        icon = { Icon(item.icon, contentDescription = item.label) },
                        label = { Text(item.label) },
                    )
                }
            }
        },
    ) { padding ->
        NavHost(
            navController = navController,
            startDestination = Routes.HOME,
            modifier = Modifier.padding(padding),
        ) {
            composable(Routes.HOME) { HomeScreen(viewModel, navController::navigate) }
            composable(Routes.PRODUCTS) { ProductsScreen(viewModel, navController::navigate) }
            composable(
                "${Routes.PRODUCT_DETAIL}/{productId}",
                arguments = listOf(navArgument("productId") { type = NavType.StringType }),
            ) { entry ->
                ProductDetailScreen(
                    productId = entry.arguments?.getString("productId").orEmpty(),
                    viewModel = viewModel,
                    onBack = navController::popBackStack,
                )
            }
            composable(Routes.CART) { CartScreen(viewModel) }
            composable(Routes.PROFILE) { ProfileScreen(viewModel) }
        }
    }
}

object Routes {
    const val HOME = "home"
    const val PRODUCTS = "products"
    const val PRODUCT_DETAIL = "product"
    const val CART = "cart"
    const val PROFILE = "profile"

    fun product(id: String) = "$PRODUCT_DETAIL/$id"
}
