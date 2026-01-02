// API Base URL
const API_BASE = '/api/v1';

// ==================== Initialize ==================== 
document.addEventListener('DOMContentLoaded', () => {
    loadStats();
    loadCampaigns();
    loadProviders();
    loadLists();
    loadSuppressions();

    // Setup seed test form
    document.getElementById('seed-test-form')?.addEventListener('submit', runSeedTest);
});

// ==================== Navigation ====================
function showSection(section) {
    // Hide all sections
    document.querySelectorAll('.content-section').forEach(el => {
        el.classList.remove('active');
    });

    // Show selected section
    document.getElementById(`${section}-section`)?.classList.add('active');

    // Update nav
    document.querySelectorAll('.nav-item').forEach(el => {
        el.classList.remove('active');
    });
    event.target.closest('.nav-item')?.classList.add('active');

    // Update title
    const titles = {
        'dashboard': 'Dashboard',
        'campaigns': 'Campaigns',
        'providers': 'Email Providers',
        'lists': 'Email Lists',
        'seed-test': 'Inbox Seed Test',
        'suppressions': 'Suppression List'
    };
    document.getElementById('page-title').textContent = titles[section] || 'Dashboard';
}

// ==================== Modal Management ====================
function openModal(modalName) {
    document.getElementById('modal-overlay').classList.add('active');
    document.getElementById(`${modalName}-modal`)?.classList.add('active');

    // Load select options
    if (modalName === 'create-campaign') {
        loadProviderOptions('provider_id');
        loadListOptions('list_id');
    }
}

function closeModal() {
    document.getElementById('modal-overlay').classList.remove('active');
    document.querySelectorAll('.modal').forEach(m => m.classList.remove('active'));
}

// ==================== API Calls ====================
async function api(endpoint, method = 'GET', data = null) {
    const options = {
        method,
        headers: { 'Content-Type': 'application/json' }
    };

    if (data) {
        options.body = JSON.stringify(data);
    }

    const response = await fetch(`${API_BASE}${endpoint}`, options);
    return response.json();
}

// ==================== Load Data ====================
async function loadStats() {
    try {
        const stats = await api('/stats');
        document.getElementById('stat-campaigns').textContent = stats.total_campaigns || 0;
        document.getElementById('stat-sent').textContent = formatNumber(stats.total_sent || 0);
        document.getElementById('stat-providers').textContent = stats.total_providers || 0;
        document.getElementById('stat-suppressions').textContent = stats.suppressions || 0;
    } catch (e) {
        console.error('Failed to load stats:', e);
    }
}

async function loadCampaigns() {
    try {
        const campaigns = await api('/campaigns');
        renderCampaignsTable(campaigns, 'campaigns-table');
        renderCampaignsTable(campaigns, 'all-campaigns-table', true);
    } catch (e) {
        console.error('Failed to load campaigns:', e);
    }
}

function renderCampaignsTable(campaigns, tableId, full = false) {
    const tbody = document.querySelector(`#${tableId} tbody`);
    if (!tbody) return;

    if (!campaigns || campaigns.length === 0) {
        tbody.innerHTML = '<tr><td colspan="9" style="text-align:center;color:var(--text-muted);">No campaigns yet</td></tr>';
        return;
    }

    tbody.innerHTML = campaigns.slice(0, full ? 100 : 5).map(c => `
        <tr>
            ${full ? `<td>${c.id}</td>` : ''}
            <td>${escapeHtml(c.name)}</td>
            <td>${escapeHtml(c.subject)}</td>
            <td><span class="status-badge ${c.status}">${c.status}</span></td>
            ${full ? `<td>${c.total_recipients}</td>` : ''}
            <td>${c.sent_count}</td>
            <td>${c.failed_count}</td>
            ${full ? `<td>${formatDate(c.created_at)}</td>` : ''}
            <td>
                ${c.status === 'draft' ? `<button class="btn btn-sm btn-success" onclick="startCampaign(${c.id})">Start</button>` : ''}
                ${c.status === 'processing' ? `<button class="btn btn-sm btn-secondary" onclick="viewProgress(${c.id})">Progress</button>` : ''}
                <button class="btn btn-sm btn-secondary" onclick="exportEvents(${c.id})">Export</button>
                <button class="btn btn-sm btn-danger" onclick="deleteCampaign(${c.id})">Delete</button>
            </td>
        </tr>
    `).join('');
}

async function loadProviders() {
    try {
        const providers = await api('/providers');
        const grid = document.getElementById('providers-grid');
        if (!grid) return;

        if (!providers || providers.length === 0) {
            grid.innerHTML = '<p style="color:var(--text-muted);">No providers configured. Add one to get started.</p>';
            return;
        }

        grid.innerHTML = providers.map(p => `
            <div class="provider-card">
                <div class="provider-card-header">
                    <h4>${escapeHtml(p.name)}</h4>
                    <span class="provider-type">${p.type}</span>
                </div>
                <div class="provider-stats">
                    <div class="provider-stat">
                        <span class="value">${p.sent_today}</span>
                        <span class="label">Sent Today</span>
                    </div>
                    <div class="provider-stat">
                        <span class="value">${p.daily_limit}</span>
                        <span class="label">Daily Limit</span>
                    </div>
                </div>
                <div class="provider-actions">
                    <button class="btn btn-sm btn-secondary" onclick="testProvider(${p.id})">Test</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteProvider(${p.id})">Delete</button>
                </div>
            </div>
        `).join('');

        // Also update seed test dropdown
        loadProviderOptions('seed-provider');
    } catch (e) {
        console.error('Failed to load providers:', e);
    }
}

async function loadLists() {
    try {
        const lists = await api('/lists');
        const tbody = document.querySelector('#lists-table tbody');
        if (!tbody) return;

        if (!lists || lists.length === 0) {
            tbody.innerHTML = '<tr><td colspan="5" style="text-align:center;color:var(--text-muted);">No lists yet</td></tr>';
            return;
        }

        tbody.innerHTML = lists.map(l => `
            <tr>
                <td>${escapeHtml(l.name)}</td>
                <td>${escapeHtml(l.description || '-')}</td>
                <td>${l.total_count}</td>
                <td>${l.active_count}</td>
                <td>
                    <button class="btn btn-sm btn-primary" onclick="openUploadModal(${l.id})">Upload CSV</button>
                    <button class="btn btn-sm btn-secondary" onclick="viewRecipients(${l.id})">View</button>
                </td>
            </tr>
        `).join('');
    } catch (e) {
        console.error('Failed to load lists:', e);
    }
}

async function loadSuppressions() {
    try {
        const result = await api('/suppressions');
        const tbody = document.querySelector('#suppressions-table tbody');
        if (!tbody) return;

        if (!result.emails || result.emails.length === 0) {
            tbody.innerHTML = '<tr><td colspan="2" style="text-align:center;color:var(--text-muted);">No suppressions</td></tr>';
            return;
        }

        tbody.innerHTML = result.emails.map(email => `
            <tr>
                <td>${escapeHtml(email)}</td>
                <td>
                    <button class="btn btn-sm btn-danger" onclick="removeSuppression('${escapeHtml(email)}')">Remove</button>
                </td>
            </tr>
        `).join('');
    } catch (e) {
        console.error('Failed to load suppressions:', e);
    }
}

async function loadProviderOptions(selectId) {
    try {
        const providers = await api('/providers');
        const select = document.querySelector(`[name="${selectId}"], #${selectId}`);
        if (!select) return;

        select.innerHTML = '<option value="">Select Provider</option>' +
            providers.map(p => `<option value="${p.id}">${escapeHtml(p.name)} (${p.type})</option>`).join('');
    } catch (e) {
        console.error('Failed to load provider options:', e);
    }
}

async function loadListOptions(selectId) {
    try {
        const lists = await api('/lists');
        const select = document.querySelector(`[name="${selectId}"]`);
        if (!select) return;

        select.innerHTML = '<option value="">Select List</option>' +
            lists.map(l => `<option value="${l.id}">${escapeHtml(l.name)} (${l.total_count})</option>`).join('');
    } catch (e) {
        console.error('Failed to load list options:', e);
    }
}

// ==================== CRUD Operations ====================
async function createCampaign(event) {
    event.preventDefault();
    const form = event.target;
    const data = {
        name: form.name.value,
        subject: form.subject.value,
        from_email: form.from_email.value,
        from_name: form.from_name.value,
        html_body: form.html_body.value,
        provider_id: parseInt(form.provider_id.value),
        list_id: parseInt(form.list_id.value)
    };

    try {
        const result = await api('/campaigns', 'POST', data);
        if (result.id) {
            alert('Campaign created successfully!');
            closeModal();
            loadCampaigns();
            loadStats();
        } else {
            alert('Error: ' + (result.error || 'Unknown error'));
        }
    } catch (e) {
        alert('Failed to create campaign: ' + e.message);
    }
}

async function createProvider(event) {
    event.preventDefault();
    const form = event.target;
    const type = form.type.value;

    const config = { from_email: form.from_email.value };

    if (type === 'smtp') {
        config.host = form.host.value;
        config.port = parseInt(form.port.value);
        config.username = form.username.value;
        config.password = form.password.value;
        config.use_tls = form.use_tls.checked;
    } else {
        config.api_key = form.api_key.value;
        if (type === 'mailgun') {
            config.domain = form.domain.value;
        }
    }

    const data = {
        name: form.name.value,
        type: type,
        config: config
    };

    try {
        const result = await api('/providers', 'POST', data);
        if (result.id) {
            alert('Provider added successfully!');
            closeModal();
            loadProviders();
            loadStats();
        } else {
            alert('Error: ' + (result.error || 'Unknown error'));
        }
    } catch (e) {
        alert('Failed to add provider: ' + e.message);
    }
}

async function createList(event) {
    event.preventDefault();
    const form = event.target;
    const data = {
        name: form.name.value,
        description: form.description.value
    };

    try {
        const result = await api('/lists', 'POST', data);
        if (result.id) {
            alert('List created successfully!');
            closeModal();
            loadLists();
            loadStats();
        } else {
            alert('Error: ' + (result.error || 'Unknown error'));
        }
    } catch (e) {
        alert('Failed to create list: ' + e.message);
    }
}

function openUploadModal(listId) {
    document.getElementById('upload-list-id').value = listId;
    openModal('upload-recipients');
}

async function uploadRecipients(event) {
    event.preventDefault();
    const form = event.target;
    const listId = form.list_id.value;
    const formData = new FormData();
    formData.append('file', form.file.files[0]);

    try {
        const response = await fetch(`${API_BASE}/lists/${listId}/recipients`, {
            method: 'POST',
            body: formData
        });
        const result = await response.json();

        if (result.added !== undefined) {
            alert(`Uploaded ${result.added} recipients!`);
            closeModal();
            loadLists();
        } else {
            alert('Error: ' + (result.error || 'Unknown error'));
        }
    } catch (e) {
        alert('Failed to upload: ' + e.message);
    }
}

async function startCampaign(id) {
    if (!confirm('Start this campaign?')) return;

    try {
        const result = await api(`/campaigns/${id}/start`, 'POST');
        alert(result.message || 'Campaign started!');
        loadCampaigns();
    } catch (e) {
        alert('Failed to start campaign: ' + e.message);
    }
}

async function deleteCampaign(id) {
    if (!confirm('Delete this campaign?')) return;

    try {
        await api(`/campaigns/${id}`, 'DELETE');
        loadCampaigns();
        loadStats();
    } catch (e) {
        alert('Failed to delete campaign: ' + e.message);
    }
}

async function testProvider(id) {
    try {
        const result = await api(`/providers/${id}/test`, 'POST');
        alert(result.success ? 'Connection successful!' : 'Connection failed: ' + result.message);
    } catch (e) {
        alert('Test failed: ' + e.message);
    }
}

async function deleteProvider(id) {
    if (!confirm('Delete this provider?')) return;

    try {
        await api(`/providers/${id}`, 'DELETE');
        loadProviders();
        loadStats();
    } catch (e) {
        alert('Failed to delete provider: ' + e.message);
    }
}

async function removeSuppression(email) {
    if (!confirm(`Remove ${email} from suppression list?`)) return;

    try {
        await api(`/suppressions/${encodeURIComponent(email)}`, 'DELETE');
        loadSuppressions();
        loadStats();
    } catch (e) {
        alert('Failed to remove suppression: ' + e.message);
    }
}

function exportEvents(campaignId) {
    window.location.href = `${API_BASE}/campaigns/${campaignId}/export`;
}

function exportSuppressions() {
    window.location.href = `${API_BASE}/suppressions/export`;
}

// ==================== Seed Test ====================
async function runSeedTest(event) {
    event.preventDefault();

    const providerId = document.getElementById('seed-provider').value;
    const emails = document.getElementById('seed-emails').value.split('\n').filter(e => e.trim());
    const subject = document.getElementById('seed-subject').value;
    const body = document.getElementById('seed-body').value;

    if (!providerId) {
        alert('Please select a provider');
        return;
    }

    if (emails.length === 0) {
        alert('Please enter at least one seed email');
        return;
    }

    const btn = event.target.querySelector('button[type="submit"]');
    btn.disabled = true;
    btn.textContent = 'Sending...';

    try {
        const result = await api('/seed-test', 'POST', {
            provider_id: parseInt(providerId),
            seed_emails: emails,
            subject: subject,
            html_body: body || undefined
        });

        showSeedResults(result);
    } catch (e) {
        alert('Seed test failed: ' + e.message);
    } finally {
        btn.disabled = false;
        btn.textContent = 'Run Seed Test';
    }
}

function showSeedResults(result) {
    const container = document.getElementById('seed-results');
    container.style.display = 'block';

    const successRate = result.success_rate.toFixed(1);
    const rateClass = successRate >= 95 ? 'success' : successRate >= 80 ? '' : 'danger';

    container.querySelector('.results-summary').innerHTML = `
        <div class="result-item success">
            <span class="value">${result.successful}</span>
            <span class="label">Sent</span>
        </div>
        <div class="result-item danger">
            <span class="value">${result.failed}</span>
            <span class="label">Failed</span>
        </div>
        <div class="result-item">
            <span class="value">${result.total}</span>
            <span class="label">Total</span>
        </div>
        <div class="result-item ${rateClass}">
            <span class="value">${successRate}%</span>
            <span class="label">Success Rate</span>
        </div>
    `;

    container.querySelector('.results-details').innerHTML = `
        <h4 style="margin:16px 0 8px;">Individual Results</h4>
        <table class="data-table">
            <thead>
                <tr><th>Email</th><th>Status</th><th>Message ID</th></tr>
            </thead>
            <tbody>
                ${result.results.map(r => `
                    <tr>
                        <td>${escapeHtml(r.email)}</td>
                        <td><span class="status-badge ${r.success ? 'completed' : 'failed'}">${r.success ? 'Sent' : 'Failed'}</span></td>
                        <td style="font-size:11px;">${escapeHtml(r.message_id || r.error || '-')}</td>
                    </tr>
                `).join('')}
            </tbody>
        </table>
        <p style="margin-top:16px;color:var(--text-muted);font-size:12px;">${result.instructions}</p>
    `;
}

// ==================== Provider Config UI ====================
function showProviderConfig(type) {
    document.getElementById('smtp-config').style.display = type === 'smtp' ? 'block' : 'none';
    document.getElementById('api-config').style.display = type && type !== 'smtp' ? 'block' : 'none';
    document.querySelector('.mailgun-only').style.display = type === 'mailgun' ? 'block' : 'none';
}

// ==================== Utility Functions ====================
function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatNumber(num) {
    if (num >= 1000000) return (num / 1000000).toFixed(1) + 'M';
    if (num >= 1000) return (num / 1000).toFixed(1) + 'K';
    return num.toString();
}

function formatDate(dateStr) {
    if (!dateStr) return '-';
    return new Date(dateStr).toLocaleDateString();
}
