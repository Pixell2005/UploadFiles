package handlers

import (
	"fmt"
	"net/http"
)

// FormPage handles GET /
// Menampilkan halaman HTML form upload
func FormPage(w http.ResponseWriter, r *http.Request) {

	html := `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
  <title>File Upload - Go</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body { font-family: Arial, sans-serif; background: #0f172a; color: #e2e8f0; min-height: 100vh; padding: 40px 20px; }
    h1 { text-align: center; font-size: 2rem; margin-bottom: 8px; color: #38bdf8; }
    p.subtitle { text-align: center; color: #94a3b8; margin-bottom: 32px; }
    .container { max-width: 700px; margin: 0 auto; }
    .card { background: #1e293b; border-radius: 12px; padding: 28px; margin-bottom: 24px; border: 1px solid #334155; }
    .card h2 { font-size: 1.1rem; margin-bottom: 16px; color: #7dd3fc; }
    .drop-area { border: 2px dashed #38bdf8; border-radius: 8px; padding: 32px; text-align: center; cursor: pointer; transition: background 0.2s; }
    .drop-area:hover { background: #0f2744; }
    .drop-area input[type=file] { display: none; }
    .drop-area label { cursor: pointer; color: #38bdf8; font-weight: bold; display: block; margin-bottom: 8px; }
    .drop-area p { color: #64748b; font-size: 0.85rem; }
    .btn { display: inline-block; margin-top: 16px; padding: 10px 28px; background: #0284c7; color: white; border: none; border-radius: 8px; cursor: pointer; font-size: 0.95rem; font-weight: bold; transition: background 0.2s; }
    .btn:hover { background: #0369a1; }
    .btn-danger { background: #dc2626; }
    .btn-danger:hover { background: #b91c1c; }
    #result { margin-top: 12px; padding: 12px; border-radius: 8px; font-size: 0.9rem; display: none; }
    .success { background: #14532d; color: #86efac; }
    .error { background: #450a0a; color: #fca5a5; }
    table { width: 100%; border-collapse: collapse; }
    th { text-align: left; padding: 10px 12px; background: #0f172a; color: #7dd3fc; font-size: 0.85rem; }
    td { padding: 10px 12px; border-bottom: 1px solid #1e293b; font-size: 0.85rem; color: #cbd5e1; word-break: break-all; }
    tr:hover td { background: #0f172a; }
    .badge { display: inline-block; padding: 2px 8px; border-radius: 4px; background: #164e63; color: #7dd3fc; font-size: 0.75rem; }
    #filename-display { margin-top: 8px; color: #7dd3fc; font-size: 0.85rem; }
  </style>
</head>
<body>
  <div class="container">
    <h1>📁 File Upload</h1>
    <p class="subtitle">Upload, lihat, dan hapus file menggunakan Go</p>

    <!-- UPLOAD CARD -->
    <div class="card">
      <h2>Upload File</h2>
      <div class="drop-area" id="dropArea">
        <label for="fileInput">🔼 Klik untuk pilih file</label>
        <input type="file" id="fileInput" name="file" />
        <p>atau drag & drop file ke sini</p>
        <p id="filename-display"></p>
      </div>
      <button class="btn" onclick="uploadFile()">Upload</button>
      <div id="result"></div>
    </div>

    <!-- FILE LIST CARD -->
    <div class="card">
      <h2>Daftar File Terupload</h2>
      <table>
        <thead>
          <tr>
            <th>#</th>
            <th>Nama File</th>
            <th>Ukuran</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody id="fileList">
          <tr><td colspan="4" style="color:#64748b">Memuat...</td></tr>
        </tbody>
      </table>
    </div>
  </div>

  <script>
    const fileInput = document.getElementById('fileInput');
    const filenameDisplay = document.getElementById('filename-display');
    const dropArea = document.getElementById('dropArea');

    fileInput.addEventListener('change', () => {
      if (fileInput.files[0]) {
        filenameDisplay.textContent = '✅ ' + fileInput.files[0].name;
      }
    });

    dropArea.addEventListener('dragover', (e) => { e.preventDefault(); dropArea.style.background = '#0f2744'; });
    dropArea.addEventListener('dragleave', () => { dropArea.style.background = ''; });
    dropArea.addEventListener('drop', (e) => {
      e.preventDefault();
      dropArea.style.background = '';
      fileInput.files = e.dataTransfer.files;
      if (fileInput.files[0]) filenameDisplay.textContent = '✅ ' + fileInput.files[0].name;
    });

    async function uploadFile() {
      const result = document.getElementById('result');
      if (!fileInput.files[0]) {
        result.className = 'error';
        result.style.display = 'block';
        result.textContent = '⚠️ Pilih file terlebih dahulu.';
        return;
      }

      const formData = new FormData();
      formData.append('file', fileInput.files[0]);

      try {
        const res = await fetch('/upload', { method: 'POST', body: formData });
        const data = await res.json();

        if (data.code === 200) {
          result.className = 'success';
          result.textContent = '✅ ' + data.message + ' → ' + data.filename + ' (' + formatSize(data.size_bytes) + ')';
          loadFiles();
        } else {
          result.className = 'error';
          result.textContent = '❌ ' + data.message;
        }
      } catch {
        result.className = 'error';
        result.textContent = '❌ Gagal terhubung ke server.';
      }

      result.style.display = 'block';
    }

    async function loadFiles() {
      const tbody = document.getElementById('fileList');
      try {
        const res = await fetch('/files');
        const data = await res.json();

        if (data.files.length === 0) {
          tbody.innerHTML = '<tr><td colspan="4" style="color:#64748b">Belum ada file.</td></tr>';
          return;
        }

        tbody.innerHTML = data.files.map((f, i) => 
          '<tr>' +
            '<td>' + (i + 1) + '</td>' +
            '<td><span class="badge">FILE</span> ' + f.filename + '</td>' +
            '<td>' + formatSize(f.size_bytes) + '</td>' +
            '<td><button class="btn btn-danger" style="padding:4px 12px;margin:0;font-size:0.8rem" onclick="deleteFile(\'' + f.filename + '\')">Hapus</button></td>' +
          '</tr>'
        ).join('');
      } catch {
        tbody.innerHTML = '<tr><td colspan="4" style="color:#f87171">Gagal memuat daftar file.</td></tr>';
      }
    }

    async function deleteFile(filename) {
      if (!confirm('Hapus file ' + filename + '?')) return;
      try {
        const res = await fetch('/delete?filename=' + encodeURIComponent(filename), { method: 'DELETE' });
        const data = await res.json();
        if (data.code === 200) loadFiles();
        else alert('Gagal: ' + data.message);
      } catch {
        alert('Gagal terhubung ke server.');
      }
    }

    function formatSize(bytes) {
      if (bytes < 1024) return bytes + ' B';
      if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
      return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
    }

    loadFiles();
  </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}
