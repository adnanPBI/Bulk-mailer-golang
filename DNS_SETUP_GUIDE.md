# 🌐 DNS Setup Guide for 95%+ Inbox Placement

Complete DNS configuration to ensure your emails reach the inbox across all major email providers.

---

## 📋 **Required DNS Records**

You **MUST** configure these 3 DNS records for any domain sending emails:

1. **SPF** (Sender Policy Framework) - Authorizes servers to send on your behalf
2. **DKIM** (DomainKeys Identified Mail) - Cryptographic signature proving authenticity  
3. **DMARC** (Domain-based Message Authentication) - Tells receivers what to do with failures

---

## 🔧 **1. SPF Record Setup**

### What is SPF?
SPF lists which mail servers are allowed to send email for your domain.

### How to Create SPF Record

Add a **TXT record** to your DNS:

```dns
Type: TXT
Name: @ (or your domain)
Value: v=spf1 include:_spf.google.com include:sendgrid.net include:servers.mcsv.net ~all
```

### Provider-Specific SPF Values

| Provider | Include Directive |
|----------|-------------------|
| **Gmail/Google Workspace** | `include:_spf.google.com` |
| **SendGrid** | `include:sendgrid.net` |
| **Mailgun** | `include:mailgun.org` |
| **Amazon SES** | `include:amazonses.com` |
| **Postmark** | `include:spf.mtasv.net` |
| **Mailjet** | `include:spf.mailjet.com` |
| **Office 365** | `include:spf.protection.outlook.com` |

### Complete SPF Examples

**Using Gmail SMTP only:**
```dns
v=spf1 include:_spf.google.com ~all
```

**Using SendGrid API:**
```dns
v=spf1 include:sendgrid.net ~all
```

**Using multiple providers:**
```dns
v=spf1 include:_spf.google.com include:sendgrid.net include:amazonses.com ~all
```

**Using custom mail server:**
```dns
v=spf1 ip4:192.168.1.100 include:sendgrid.net ~all
```

### SPF Mechanisms Explained

| Mechanism | Meaning | Recommended |
|-----------|---------|-------------|
| `~all` | Soft fail (mark as spam) | ✅ **Use this** |
| `-all` | Hard fail (reject) | ⚠️ Only if 100% confident |
| `?all` | Neutral (accept) | ❌ Too permissive |
| `+all` | Pass all | ❌ **Never use** |

---

## 🔐 **2. DKIM Record Setup**

### What is DKIM?
DKIM adds a digital signature to your emails that receivers can verify.

### How to Get DKIM Keys

**For Gmail/Google Workspace:**
1. Go to Google Admin Console → Apps → Google Workspace → Gmail → Authenticate email
2. Click "Generate new record"
3. Copy the selector and key

**For SendGrid:**
1. Go to Settings → Sender Authentication → Authenticate Your Domain
2. Follow wizard to get DKIM records

**For Amazon SES:**
1. Go to SES Console → Verified identities → Your domain → DKIM tab
2. Copy the 3 CNAME records provided

**For Mailgun:**
1. Go to Sending → Domains → Select domain → DNS Records
2. Copy the TXT records for DKIM

### DKIM Record Format

Add a **TXT record** (or CNAME for some providers):

```dns
Type: TXT
Name: default._domainkey (or selector provided by your ESP)
Value: v=DKIM1; k=rsa; p=MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQ...
```

### Provider-Specific DKIM Setup

#### **Gmail/Google Workspace**
```dns
Type: TXT
Name: google._domainkey
Value: v=DKIM1; k=rsa; p=<your-public-key>
```

#### **SendGrid**
```dns
Type: CNAME
Name: s1._domainkey
Value: s1.domainkey.u123456.wl.sendgrid.net

Type: CNAME  
Name: s2._domainkey
Value: s2.domainkey.u123456.wl.sendgrid.net
```

#### **Amazon SES**
```dns
Type: CNAME
Name: abc123._domainkey
Value: abc123.dkim.amazonses.com

(Repeat for all 3 CNAME records)
```

---

## 🛡️ **3. DMARC Record Setup**

### What is DMARC?
DMARC tells email receivers what to do if SPF or DKIM checks fail.

### How to Create DMARC Record

Add a **TXT record**:

```dns
Type: TXT
Name: _dmarc
Value: v=DMARC1; p=none; rua=mailto:dmarc-reports@yourdomain.com; ruf=mailto:dmarc-failures@yourdomain.com; pct=100
```

### DMARC Policies

| Policy | Effect | When to Use |
|--------|--------|-------------|
| `p=none` | Monitor only (no action) | ✅ **Start here** |
| `p=quarantine` | Send to spam if fail | Use after 2-4 weeks |
| `p=reject` | Reject if fail | ⚠️ Only when 100% confident |

### DMARC Record Breakdown

```dns
v=DMARC1;                                    # Version
p=quarantine;                                # Policy for domain
sp=quarantine;                               # Policy for subdomains
rua=mailto:dmarc@yourdomain.com;            # Aggregate reports
ruf=mailto:dmarc-forensic@yourdomain.com;   # Forensic reports
pct=100;                                     # Apply to 100% of emails
adkim=r;                                     # Relaxed DKIM alignment
aspf=r                                       # Relaxed SPF alignment
```

### Recommended DMARC Progression

**Week 1-2: Monitor Mode**
```dns
v=DMARC1; p=none; rua=mailto:reports@yourdomain.com; pct=100
```

**Week 3-4: Quarantine Mode**
```dns
v=DMARC1; p=quarantine; rua=mailto:reports@yourdomain.com; pct=100
```

**Week 5+: Reject Mode (Optional)**
```dns
v=DMARC1; p=reject; rua=mailto:reports@yourdomain.com; pct=100
```

---

## ✅ **4. Verification & Testing**

### Check Your DNS Records

Use these tools to verify your setup:

1. **MXToolbox** - https://mxtoolbox.com/SuperTool.aspx
   - Check SPF: `SPF:yourdomain.com`
   - Check DKIM: Enter your selector
   - Check DMARC: `DMARC:yourdomain.com`

2. **Google Admin Toolbox** - https://toolbox.googleapps.com/apps/checkmx/
   - Comprehensive DNS check
   - Shows all records

3. **DMARC Analyzer** - https://www.dmarcanalyzer.com/dmarc/dmarc-record-check/
   - Validate DMARC syntax

4. **Mail-Tester** - https://www.mail-tester.com/
   - Send test email
   - Get spam score /10

### DNS Propagation Time

⏱️ **Wait 24-48 hours** after adding DNS records for full propagation.

You can check propagation status at: https://dnschecker.org/

---

## 📧 **5. Domain-Specific Requirements**

### Gmail (@gmail.com)

**Requirements:**
- ✅ Valid SPF record
- ✅ Valid DKIM signature
- ✅ DMARC set to at least `p=none`
- ✅ PTR/rDNS record (reverse DNS)
- ✅ Valid from address

**Additional Tips:**
- Use Google Postmaster Tools: https://postmaster.google.com
- Monitor domain reputation
- Avoid sudden volume spikes
- Keep spam complaint rate < 0.1%

### Outlook/Hotmail (@outlook.com, @hotmail.com)

**Requirements:**
- ✅ SPF record with `-all` or `~all`
- ✅ DKIM signature
- ✅ DMARC policy
- ✅ SNDS registration (Sender Network Data Sharing)

**Additional Tips:**
- Sign up for SNDS: https://sendersupport.olc.protection.outlook.com/snds/
- Monitor complaint rates
- Implement List-Unsubscribe header

### Yahoo (@yahoo.com)

**Requirements:**
- ✅ SPF record
- ✅ DKIM with 1024-bit or larger key
- ✅ DMARC with `p=reject` or `p=quarantine` (strict)

**Additional Tips:**
- Yahoo is **very strict** on DMARC
- Use feedback loops: https://help.yahoo.com/kb/postmaster/SLN3438.html
- Keep bounce rate < 5%

### AOL (@aol.com)

**Requirements:**
- Same as Yahoo (owned by Yahoo)
- ✅ Strict DMARC enforcement

### iCloud (@icloud.com)

**Requirements:**
- ✅ SPF record
- ✅ DKIM signature
- ✅ DMARC policy
- ✅ Valid rDNS (reverse DNS)

**Additional Tips:**
- Apple uses strict filtering
- Maintain consistent sending patterns

### ProtonMail (@protonmail.com)

**Requirements:**
- ✅ SPF record
- ✅ DKIM signature
- ✅ DMARC policy

**Note:** ProtonMail has excellent spam filtering but respects proper DNS setup.

---

## 🔥 **6. Email Warmup Strategy**

Even with perfect DNS, you need to **warm up** your sending domain:

### Week-by-Week Warmup Schedule

| Week | Daily Volume | Recipients | Notes |
|------|-------------|------------|-------|
| **Week 1** | 50-100 | Engaged users only | Start slow |
| **Week 2** | 200-500 | Best engaged list | Monitor metrics |
| **Week 3** | 1,000-2,000 | Broader list | Watch spam complaints |
| **Week 4** | 5,000-10,000 | Full list | Increase gradually |
| **Week 5+** | 10,000+ | Production volume | Maintain reputation |

### Warmup Best Practices

1. **Start with engaged subscribers**
   - People who recently opened your emails
   - Confirmed opt-ins

2. **Increase volume gradually**
   - Double volume every 3-4 days
   - Don't jump from 100 to 10,000

3. **Monitor key metrics**
   - Open rate > 20%
   - Click rate > 2%
   - Bounce rate < 5%
   - Spam complaint rate < 0.1%

4. **Maintain consistency**
   - Send at same time of day
   - Same sending frequency
   - Similar content types

---

## 🎯 **7. Content Best Practices**

### To Avoid Spam Filters

❌ **Avoid:**
- ALL CAPS SUBJECT LINES
- Excessive exclamation marks!!!
- Spam trigger words: "FREE", "ACT NOW", "URGENT"
- URL shorteners (bit.ly, etc.)
- Large images without text
- Misleading subject lines

✅ **Do:**
- Personalize messages (`Hi {{first_name}}`)
- Include plain text alternative
- Add unsubscribe link
- Use legitimate from address
- Match "From Name" and "From Email"
- Include physical address in footer
- Keep HTML clean (no broken tags)

### Email Headers to Include

```
List-Unsubscribe: <mailto:unsubscribe@yourdomain.com>
List-Unsubscribe-Post: List-Unsubscribe=One-Click
Precedence: bulk
```

---

## 📊 **8. Monitoring & Maintenance**

### Daily Monitoring

Check these metrics daily:
- ✅ Delivery rate (>95%)
- ✅ Open rate (industry average)
- ✅ Bounce rate (<5%)
- ✅ Spam complaint rate (<0.1%)

### Weekly Tasks

- Review DMARC reports
- Check domain reputation scores
- Monitor blacklist status
- Review spam complaints

### Tools for Monitoring

1. **Google Postmaster Tools**
   - Domain reputation
   - Spam rate
   - Feedback loop

2. **Microsoft SNDS**
   - Outlook/Hotmail reputation
   - Complaint rates

3. **MXToolbox Blacklist Check**
   - Check if you're blacklisted
   - https://mxtoolbox.com/blacklists.aspx

4. **Sender Score**
   - Email reputation score
   - https://senderscore.org/

---

## 🚨 **Common Issues & Solutions**

### Issue: Emails going to spam

**Solutions:**
1. ✅ Verify SPF, DKIM, DMARC are passing
2. ✅ Check content for spam triggers
3. ✅ Ensure IP/domain not blacklisted
4. ✅ Reduce sending volume temporarily
5. ✅ Improve engagement (better targeting)

### Issue: High bounce rate

**Solutions:**
1. ✅ Clean email list (remove invalid addresses)
2. ✅ Use double opt-in
3. ✅ Implement email validation
4. ✅ Remove hard bounces immediately

### Issue: Low engagement

**Solutions:**
1. ✅ Segment your list
2. ✅ Personalize content
3. ✅ Test subject lines
4. ✅ Optimize send times
5. ✅ Re-engagement campaigns

---

## ✅ **Final Checklist**

Before sending your first campaign, verify:

- [ ] SPF record configured and validated
- [ ] DKIM signature enabled and validated  
- [ ] DMARC policy set (start with `p=none`)
- [ ] Reverse DNS (PTR) configured
- [ ] Domain not on blacklists
- [ ] Test email passes mail-tester.com (score 8+/10)
- [ ] From address matches domain
- [ ] Unsubscribe link included
- [ ] Physical address in footer
- [ ] Plain text alternative included
- [ ] Content reviewed for spam triggers
- [ ] Seed accounts ready for testing
- [ ] Warmup schedule planned

---

## 📚 **Additional Resources**

- **SPF Record Generator**: https://www.spfwizard.net/
- **DKIM Record Generator**: https://dkimcore.org/tools/keycheck.html
- **DMARC Generator**: https://www.kitterman.com/dmarc/assistant.html
- **Email Authentication Guide**: https://www.m3aawg.org/
- **CAN-SPAM Compliance**: https://www.ftc.gov/tips-advice/business-center/guidance/can-spam-act-compliance-guide-business

---

## 🎓 **Summary**

To achieve **95%+ inbox placement**, you need:

1. ✅ **Perfect DNS setup** (SPF + DKIM + DMARC)
2. ✅ **Quality content** (no spam triggers)
3. ✅ **Clean email list** (engaged subscribers)
4. ✅ **Proper warmup** (gradual volume increase)
5. ✅ **Consistent monitoring** (daily metrics check)
6. ✅ **Good sender reputation** (low complaints, high engagement)

**Remember**: DNS setup is just the **foundation**. Inbox placement also depends on content quality, list hygiene, and sender reputation.

---

**Need Help?** Check the verification endpoints in the Go platform:
```bash
# Test DNS records
curl http://localhost:8080/api/v1/dns-check?domain=yourdomain.com

# Run seed test
curl -X POST http://localhost:8080/api/v1/seed-test \
  -d '{"provider_id":1,"seed_emails":[...]}'
```
