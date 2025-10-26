document.getElementById('uploadForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData();
    formData.append('cv', document.getElementById('cv').files[0]);
    formData.append('report', document.getElementById('report').files[0]);

    const uploadRes = await fetch('/upload', { method: 'POST', body: formData });
    const { cv_id, report_id } = await uploadRes.json();

    const evalRes = await fetch('/evaluate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            job_title: document.getElementById('jobTitle').value,
            cv_id,
            report_id
        })
    });
    const { id, status } = await evalRes.json();

    document.getElementById('progress').classList.remove('d-none');
    document.getElementById('jobId').textContent = id;

    const poll = setInterval(async () => {
        const res = await fetch(`/result/${id}`);
        const data = await res.json();
        if (data.status === 'completed') {
            clearInterval(poll);
            document.getElementById('progress').classList.add('d-none');
            document.getElementById('result').classList.remove('d-none');
            document.getElementById('resultJson').textContent = JSON.stringify(data.result, null, 2);
        }
    }, 5000);
});
