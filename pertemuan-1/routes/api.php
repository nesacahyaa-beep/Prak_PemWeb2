<?php

use App\Http\Controllers\Api\AuthController;
use App\Http\Controllers\Api\MahasiswaController;
use Illuminate\Support\Facades\Route;

// Endpoint Autentikasi Publik (dengan Rate Limiting 5 kali/menit pada Login)
Route::post('/auth/register', [AuthController::class, 'register']);
Route::post('/auth/login', [AuthController::class, 'login'])->middleware('throttle:5,1');

// Endpoint Terlindungi Sanctum
Route::middleware('auth:sanctum')->group(function () {
    Route::get('/auth/profil', [AuthController::class, 'profil']);
    Route::post('/auth/logout', [AuthController::class, 'logout']);
    Route::post('/auth/logout-semua', [AuthController::class, 'logoutSemua']);
    Route::put('/auth/password', [AuthController::class, 'ubahPassword']); // Tugas 1

    // Hak baca (Dapat diakses oleh Admin & Mahasiswa)
    Route::get('/mahasiswa', [MahasiswaController::class, 'index']);
    Route::get('/mahasiswa/{mahasiswa}', [MahasiswaController::class, 'show']);

    // Hak tulis (Perlu token ability mahasiswa:tulis)
    Route::middleware('ability:mahasiswa:tulis')->group(function () {
        Route::post('/mahasiswa', [MahasiswaController::class, 'store']);
        Route::put('/mahasiswa/{mahasiswa}', [MahasiswaController::class, 'update']);
        Route::patch('/mahasiswa/{mahasiswa}', [MahasiswaController::class, 'update']);

        // Hak hapus (Perlu token ability mahasiswa:tulis DAN Peran Admin - Tugas 2)
        Route::delete('/mahasiswa/{mahasiswa}', [MahasiswaController::class, 'destroy'])->middleware('peran.admin');
    });
});