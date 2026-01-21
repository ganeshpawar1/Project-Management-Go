// Helper to show messages
const showMessage = (elementId, text, type = 'success') => {
    const el = document.getElementById(elementId);
    el.textContent = text;
    el.className = `message ${type}`; // reset class
    setTimeout(() => {
        el.textContent = '';
        el.className = 'message';
    }, 3000);
};

// CREATE Project
document.getElementById('createForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const titleInput = document.getElementById('newTitle');
    const title = titleInput.value;
    const btn = document.getElementById('createBtn');

    if (!title) return;

    try {
        btn.disabled = true;
        const res = await fetch('/projects', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ title })
        });

        const data = await res.json();

        if (res.ok) {
            showMessage('createMessage', data.status || 'Project Created!', 'success');
            titleInput.value = '';
        } else {
            showMessage('createMessage', data.error || 'Failed to create', 'error');
        }
    } catch (err) {
        showMessage('createMessage', 'Network Error', 'error');
        console.error(err);
    } finally {
        btn.disabled = false;
    }
});

// SEARCH / GET Project
// SEARCH / GET Project
const searchProjects = async () => {
    const titleInput = document.getElementById('searchTitle');
    const title = titleInput.value;
    const resultsDiv = document.getElementById('searchResults');
    const detailsDiv = document.getElementById('projectDetails');

    // Clear previous
    resultsDiv.innerHTML = '';
    detailsDiv.classList.add('hidden');

    try {
        // Query param title
        const res = await fetch(`/projects?title=${encodeURIComponent(title)}`);
        const data = await res.json();

        if (res.ok) {
            const projects = data || [];
            if (projects.length === 0) {
                showMessage('manageMessage', 'No projects found', 'error');
                return;
            }

            projects.forEach(project => {
                const item = document.createElement('div');
                item.className = 'result-item';
                item.innerHTML = `
                    <span>${project.title}</span>
                    <small>#${project.id}</small>
                `;
                item.onclick = () => selectProject(project, item);
                resultsDiv.appendChild(item);
            });
        } else {
            showMessage('manageMessage', data.error || 'Search failed', 'error');
        }
    } catch (err) {
        showMessage('manageMessage', 'Network Error', 'error');
        console.error(err);
    }
};

const selectProject = (project, itemElement) => {
    // Highlight active
    document.querySelectorAll('.result-item').forEach(el => el.classList.remove('active'));
    itemElement.classList.add('active');

    // Populate details
    document.getElementById('displayId').textContent = project.id;
    document.getElementById('updateTitle').value = project.title;
    document.getElementById('projectDetails').classList.remove('hidden');
};

document.getElementById('searchBtn').addEventListener('click', searchProjects);

// UPDATE Project
document.getElementById('updateBtn').addEventListener('click', async () => {
    const id = document.getElementById('displayId').textContent;
    const title = document.getElementById('updateTitle').value;

    if (!title) return;

    try {
        const res = await fetch(`/projects/${id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ title })
        });

        const data = await res.json();

        if (res.ok) {
            showMessage('manageMessage', data.status || 'Updated!', 'success');
        } else {
            showMessage('manageMessage', data.error || 'Update failed', 'error');
        }
    } catch (err) {
        showMessage('manageMessage', 'Network error', 'error');
    }
});

// DELETE Project
document.getElementById('deleteBtn').addEventListener('click', async () => {
    const id = document.getElementById('displayId').textContent;

    if (!confirm('Are you sure you want to delete this project?')) return;

    try {
        const res = await fetch(`/projects/${id}`, {
            method: 'DELETE'
        });

        const data = await res.json();

        if (res.ok) {
            showMessage('manageMessage', data.status || 'Deleted!', 'success');
            document.getElementById('projectDetails').classList.add('hidden');
            // Refresh list
            searchProjects();
        } else {
            showMessage('manageMessage', data.error || 'Delete failed', 'error');
        }
    } catch (err) {
        showMessage('manageMessage', 'Network error', 'error');
    }
});
