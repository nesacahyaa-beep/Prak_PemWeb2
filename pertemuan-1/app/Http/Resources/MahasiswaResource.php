<?php

namespace App\Http\Resources;

use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

class MahasiswaResource extends JsonResource
{
    public function toArray(Request $request): array
    {
        // Hanya mengambil atribut kolom yang di-select dari database
        $data = $this->attributesToArray();

        // Sertakan data relasi programStudi secara otomatis jika di-load
        if ($this->relationLoaded('programStudi') && $this->programStudi) {
            $data['program_studi'] = $this->programStudi;
        }

        return $data;
    }
}