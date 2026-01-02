# 📬 Complete Inbox Verification & DNS Setup Guide

This guide shows you how to use the new IMAP inbox verification features and achieve 95%+ inbox placement.

---

## 🎯 **What's New**

The Go platform now includes:

1. ✅ **IMAP Inbox Verification** - Automatically check if emails land in inbox vs spam
2. ✅ **Seed Account Management** - Manage test accounts across all providers
3. ✅ **Automated Inbox Rate Calculation** - Real 95% inbox placement verification
4. ✅ **Provider-Specific Reports** - See inbox rates by Gmail, Outlook, Yahoo, etc.

---

## 🚀 **Quick Start: Running an Inbox Placement Test**

### Step 1: Add Seed Accounts

Seed accounts are test email addresses where you check inbox placement.

**Via API:**
```bash
curl -X POST http://localhost:8080/api/v1/seed-accounts \
  -H "Content-Type: application/json" \
  -d '{
    "email": "your-test@gmail.com",
    "password": "your-app-password",
    "provider": "gmail"
  }'
```

**Required Seed Accounts (for 95% verification):**
- 2-3 Gmail accounts
- 2-3 Outlook accounts  
- 1 each: Yahoo, AOL, iCloud, ProtonMail, Zoho, GMX, Mail.com

**Getting App Passwords:**

**Gmail:**
1. Enable 2FA: https://myaccount.google.com/security
2. Create app password: https://myaccount.google.com/apppasswords
3. Use the 16-character password

**Outlook:**
1. Enable 2FA: https://account.microsoft.com/security
2. Create app password under "Additional security options"

**Yahoo:**
1. Go to: https://login.yahoo.com/account/security
2. Generate app password under "App passwords"

---

### Step 2: Run Seed Test

**Via API:**
```bash
curl -X POST http://localhost:8080/api/v1/seed-test-advanced \
  -H "Content-Type: application/json" \
  -d '{
    "provider_id": 1,
    "subject": "Inbox Placement Test",
    "html_body": "<h1>Test Email</h1><p>Checking inbox placement.</p>",
    "wait_minutes": 2
  }'
```

**Via Dashboard:**
1. Navigate to "Seed Test" in sidebar
2. Select your email provider
3. Click "Run Advanced Test"
4. Wait 2-3 minutes for verification

---

### Step 3: View Results

The system will:
1. ✅ Send emails to all active seed accounts
2. ⏱️ Wait 2 minutes for delivery
3. 🔍 Connect to each inbox via IMAP
4. 📊 Check if in Inbox or Spam folder
5. 📈 Calculate inbox placement rate

**Example Result:**
```json
{
  "test_run_id": 123,
  "total_seeds": 11,
  "sent_count": 11,
  "inbox_count": 10,
  "spam_count": 1,
  "not_found_count": 0,
  "inbox_rate": 90.91,
  "status": "completed",
  "provider_breakdown": {
    "Gmail": {
      "inbox_rate": 100.0,
      "in_inbox": 2,
      "in_spam": 0
    },
    "Outlook": {
      "inbox_rate": 66.67,
      "in_inbox": 2,
      "in_spam": 1
    },
    "Yahoo": {
      "inbox_rate": 100.0,
      "in_inbox": 1,
      "in_spam": 0
    }
  }
}
```

---

## 📧 **Seed Account Setup by Provider**

### Gmail (@gmail.com)

**IMAP Settings:**
```
Host: imap.gmail.com
Port: 993
TLS: Required
```

**Setup:**
1. Enable "Less secure app access" OR use App Password
2. Enable IMAP: Settings → Forwarding and POP/IMAP → Enable IMAP

**Spam Folders:**
- `[Gmail]/Spam`
- `[Google Mail]/Spam` (for some regions)

---

### Outlook (@outlook.com, @hotmail.com)

**IMAP Settings:**
```
Host: outlook.office365.com
Port: 993
TLS: Required
```

**Spam Folders:**
- `Junk`
- `Junk Email`

---

### Yahoo (@yahoo.com)

**IMAP Settings:**
```
Host: imap.mail.yahoo.com
Port: 993
TLS: Required
```

**Setup:**
1. Generate app password: https://login.yahoo.com/account/security
2. Enable "Allow apps that use less secure sign-in"

**Spam Folders:**
- `Bulk Mail`
- `Spam`

---

### AOL (@aol.com)

**IMAP Settings:**
```
Host: imap.aol.com
Port: 993
TLS: Required
```

**Spam Folders:**
- `Spam`
- `Bulk Mail`

---

### iCloud (@icloud.com)

**IMAP Settings:**
```
Host: imap.mail.me.com
Port: 993
TLS: Required
```

**Setup:**
1. Generate app-specific password: https://appleid.apple.com/
2. Use app password, not Apple ID password

**Spam Folders:**
- `Junk`
- `Deleted Messages`

---

### ProtonMail (@protonmail.com)

**IMAP Settings:**
```
Host: 127.0.0.1
Port: 1143 (via ProtonMail Bridge)
TLS: Optional (local)
```

**Special Setup:**
ProtonMail requires the **ProtonMail Bridge** app:
1. Download: https://protonmail.com/bridge
2. Install and login
3. Get IMAP credentials from Bridge app
4. Use Bridge's local IMAP server

**Spam Folders:**
- `Spam`
- `Trash`

---

## 🎯 **Achieving 95%+ Inbox Placement**

### The Formula

```
Inbox Placement = DNS Setup (40%) + Content Quality (30%) + Sender Reputation (20%) + Technical Setup (10%)
```

### 1. Perfect DNS Setup (40%)

See [DNS_SETUP_GUIDE.md](./DNS_SETUP_GUIDE.md) for complete instructions.

**Must have:**
- ✅ SPF record
- ✅ DKIM signature
- ✅ DMARC policy
- ✅ Reverse DNS (PTR)

**Quick Check:**
```bash
# Check your DNS records
curl http://localhost:8080/api/v1/dns-check?domain=yourdomain.com
```

---

### 2. Content Quality (30%)

**Subject Line Best Practices:**
- ✅ Keep under 50 characters
- ✅ Personalize: `Hi {{first_name}}`
- ✅ Be specific and relevant
- ❌ Avoid: ALL CAPS
- ❌ Avoid: Too many !!!
- ❌ Avoid: $$$, FREE, URGENT

**Body Content:**
- ✅ Proper HTML structure
- ✅ Include plain text version
- ✅ Text-to-image ratio > 60% text
- ✅ Include unsubscribe link
- ✅ Add physical address in footer
- ❌ Avoid: Shortened URLs (bit.ly)
- ❌ Avoid: Excessive links (>5)
- ❌ Avoid: Large images without alt text

**Headers to Include:**
```
List-Unsubscribe: <mailto:unsub@domain.com>
List-Unsubscribe-Post: List-Unsubscribe=One-Click
Precedence: bulk
```

---

### 3. Sender Reputation (20%)

**Maintain Good Reputation:**
- ✅ Keep spam complaint rate < 0.1%
- ✅ Keep bounce rate < 5%
- ✅ Engagement rate > 20%
- ✅ Consistent sending schedule
- ✅ Gradual volume increase (warmup)

**Email Warmup Schedule:**

| Week | Daily Volume | Notes |
|------|-------------|-------|
| Week 1 | 50-100 | Engaged users only |
| Week 2 | 200-500 | Best responders |
| Week 3 | 1,000-2,000 | Broader list |
| Week 4 | 5,000-10,000 | Production volume |

---

### 4. Technical Setup (10%)

- ✅ Use reputable ESP (SendGrid/SES/Postmark)
- ✅ Dedicated IP (for high volume)
- ✅ Proper authentication
- ✅ List hygiene (remove bounces)
- ✅ Double opt-in

---

## 📊 **Monitoring Dashboard**

### View Seed Test History

```bash
# Get all test runs
curl http://localhost:8080/api/v1/seed-test-runs

# Get specific test details
curl http://localhost:8080/api/v1/seed-test-runs/123
```

### Export Results

```bash
# Export test results as CSV
curl http://localhost:8080/api/v1/seed-test-runs/123/export > results.csv
```

---

## 🔧 **API Endpoints**

### Seed Account Management

```bash
# List seed accounts
GET /api/v1/seed-accounts

# Add seed account
POST /api/v1/seed-accounts
{
  "email": "test@gmail.com",
  "password": "app-password",
  "provider": "gmail"
}

# Update seed account
PUT /api/v1/seed-accounts/:id
{
  "password": "new-app-password",
  "is_active": true
}

# Delete seed account
DELETE /api/v1/seed-accounts/:id
```

### Inbox Testing

```bash
# Run basic seed test (send only)
POST /api/v1/seed-test
{
  "provider_id": 1,
  "seed_emails": ["test@gmail.com", "test@outlook.com"]
}

# Run advanced test (send + verify)
POST /api/v1/seed-test-advanced
{
  "provider_id": 1,
  "subject": "Test",
  "html_body": "<h1>Test</h1>",
  "wait_minutes": 2
}

# Get test results
GET /api/v1/seed-test-runs/:id

# List all tests
GET /api/v1/seed-test-runs

# Export results
GET /api/v1/seed-test-runs/:id/export
```

---

## 🎓 **Troubleshooting**

### Issue: Can't connect to Gmail IMAP

**Solution:**
1. Enable "Less secure app access" OR
2. Generate app password (recommended): https://myaccount.google.com/apppasswords
3. Enable IMAP in Gmail settings
4. Check firewall allows port 993

### Issue: ProtonMail verification failing

**Solution:**
ProtonMail requires Bridge app:
1. Download ProtonMail Bridge
2. Install and login
3. Use Bridge's localhost IMAP (127.0.0.1:1143)

### Issue: Emails landing in spam

**Check these:**
1. ✅ SPF record configured?
2. ✅ DKIM signature passing?
3. ✅ DMARC policy set?
4. ✅ Domain not blacklisted?
5. ✅ Content has spam triggers?

**Test at:**
- Mail-tester.com (should score 8+/10)
- MXToolbox.com (SPF/DKIM check)

### Issue: Low inbox rate (<80%)

**Action Plan:**
1. Review DNS setup (most common issue)
2. Check content for spam triggers
3. Reduce sending volume temporarily
4. Clean email list (remove inactive)
5. Run warmup schedule again

---

## 📈 **Success Metrics**

### Target Rates

| Metric | Target | Critical |
|--------|--------|----------|
| **Inbox Rate** | >95% | >90% |
| Spam Rate | <5% | <10% |
| Bounce Rate | <2% | <5% |
| Complaint Rate | <0.1% | <0.3% |
| Open Rate | >20% | >10% |

### Provider-Specific Targets

| Provider | Inbox Rate Target | Notes |
|----------|-------------------|-------|
| Gmail | >95% | Strictest filtering |
| Outlook | >90% | Improving steadily |
| Yahoo | >92% | Strict DMARC |
| iCloud | >90% | Apple's filter |
| Others | >85% | Generally good |

---

## 🚀 **Next Steps**

1. **Add Seed Accounts** (at least 2 per major provider)
2. **Configure DNS** ([DNS_SETUP_GUIDE.md](./DNS_SETUP_GUIDE.md))
3. **Run First Seed Test** - Check baseline
4. **Improve Issues** - Fix DNS/content as needed
5. **Re-test Weekly** - Monitor improvements
6. **Start Campaign** - When inbox rate >95%

---

## 📚 **Related Guides**

- [DNS_SETUP_GUIDE.md](./DNS_SETUP_GUIDE.md) - Complete DNS configuration
- [PROVIDER_COMPARISON.md](./PROVIDER_COMPARISON.md) - Compare email providers
- [README.md](./README.md) - Platform overview

---

**Need Help?** The inbox verification system will tell you exactly which providers need improvement!
