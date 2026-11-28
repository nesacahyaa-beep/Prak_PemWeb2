<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

class UpdateMatakuliahRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    public function rules(): array
    {
        // Mengambil ID matakuliah dari rute URL
        $matakuliahId = $this->route('matakuliah'); 

        return [
            'kode' => [
                'required',
                'string',
                Rule::unique('matakuliahs', 'kode')->ignore($matakuliahId), // Abaikan ID saat ini
            ],
            'nama'     => 'required|string|max:255',
            'sks'      => 'required|integer|min:1|max:6',
            'semester' => 'required|integer|min:1|max:8',
        ];
    }
}