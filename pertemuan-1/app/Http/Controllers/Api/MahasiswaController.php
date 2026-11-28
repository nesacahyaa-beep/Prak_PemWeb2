<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Controller;
use App\Http\Requests\StoreMahasiswaRequest;
use App\Http\Requests\UpdateMahasiswaRequest;
use App\Http\Resources\MahasiswaResource;
use App\Models\Mahasiswa;
use App\Models\ProgramStudi;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

class MahasiswaController extends Controller
{
    public function index(Request $request): AnonymousResourceCollection
    {
        $kueri = Mahasiswa::query()->with('programStudi');

        // Fitur Filter Kolom / Dynamic Fields (Tugas 3)
        if ($request->has('fields')) {
            $fields = explode(',', $request->query('fields'));
            $allowedFields = ['id', 'program_studi_id', 'nim', 'nama', 'email', 'angkatan', 'ipk'];

            $selectedFields = array_intersect($fields, $allowedFields);

            // Selalu sertakan 'id' dan 'program_studi_id' agar relasi & resource tidak error
            if (!in_array('id', $selectedFields)) {
                $selectedFields[] = 'id';
            }
            if (!in_array('program_studi_id', $selectedFields)) {
                $selectedFields[] = 'program_studi_id';
            }

            if (!empty($selectedFields)) {
                $kueri->select($selectedFields);
            }
        }

        // Fitur Pencarian Kata Kunci
        if ($request->filled('cari')) {
            $kataKunci = $request->query('cari');

            $kueri->where(function ($sub) use ($kataKunci) {
                $sub->where('nama', 'like', '%' . $kataKunci . '%')
                    ->orWhere('nim', 'like', '%' . $kataKunci . '%');
            });
        }

        // Filter Angkatan
        if ($request->filled('angkatan')) {
            $kueri->where('angkatan', $request->integer('angkatan'));
        }

        // Filter Program Studi ID
        if ($request->filled('program_studi_id')) {
            $kueri->where('program_studi_id', $request->integer('program_studi_id'));
        }

        // Pengurutan Data (Sorting)
        $urutan = $request->query('urut', 'nama');
        $arah = $request->query('arah', 'asc');
        $kolomDiizinkan = ['nama', 'nim', 'angkatan', 'ipk'];

        if (in_array($urutan, $kolomDiizinkan, true)) {
            $kueri->orderBy($urutan, $arah === 'desc' ? 'desc' : 'asc');
        }

        // Pagination
        $perHalaman = min($request->integer('per_halaman', 10), 100);

        return MahasiswaResource::collection($kueri->paginate($perHalaman));
    }

    public function store(StoreMahasiswaRequest $request): JsonResponse
    {
        $mahasiswa = Mahasiswa::create($request->validated());
        $mahasiswa->load('programStudi');

        return response()->json([
            'sukses' => true,
            'pesan' => 'Data mahasiswa berhasil dibuat',
            'data' => new MahasiswaResource($mahasiswa),
        ], 201);
    }

    public function show(Mahasiswa $mahasiswa): JsonResponse
    {
        $mahasiswa->load('programStudi');

        return response()->json([
            'sukses' => true,
            'data' => new MahasiswaResource($mahasiswa),
        ]);
    }

    public function update(UpdateMahasiswaRequest $request, Mahasiswa $mahasiswa): JsonResponse
    {
        $mahasiswa->update($request->validated());
        $mahasiswa->load('programStudi');

        return response()->json([
            'sukses' => true,
            'pesan' => 'Data mahasiswa berhasil diperbarui',
            'data' => new MahasiswaResource($mahasiswa),
        ]);
    }

    public function destroy(Mahasiswa $mahasiswa): JsonResponse
    {
        $mahasiswa->delete();

        return response()->json([
            'sukses' => true,
            'pesan' => 'Data mahasiswa berhasil dihapus',
        ]);
    }

    // Method Tugas 2: GET /api/program-studi/{id}/mahasiswa
    public function mahasiswaByProdi($id): AnonymousResourceCollection
    {
        $programStudi = ProgramStudi::findOrFail($id);
        $mahasiswa = $programStudi->mahasiswa()->paginate(10);

        return MahasiswaResource::collection($mahasiswa);
    }
}