package liveinv

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// AWS EC2: DescribeInstances je Region über die Query-API, signiert mit
// Signature Version 4 (ohne AWS-SDK). Zugang: Access Key in der Quelle,
// sonst AWS_ACCESS_KEY_ID/… aus der Umgebung, sonst ~/.aws/credentials
// (Profil der Quelle, AWS_PROFILE oder „default“). Recht:
// ec2:DescribeInstances.

type awsCreds struct {
	ID, Secret, Token string
}

// awsNow ist austauschbar für Tests.
var awsNow = time.Now

func (c *client) awsCreds() (awsCreds, error) {
	if c.src.TokenID != "" && c.secret != "" {
		return awsCreds{ID: c.src.TokenID, Secret: c.secret}, nil
	}
	if id, sec := os.Getenv("AWS_ACCESS_KEY_ID"), os.Getenv("AWS_SECRET_ACCESS_KEY"); id != "" && sec != "" && c.src.Profile == "" {
		return awsCreds{ID: id, Secret: sec, Token: os.Getenv("AWS_SESSION_TOKEN")}, nil
	}
	prof := c.src.Profile
	if prof == "" {
		prof = os.Getenv("AWS_PROFILE")
	}
	if prof == "" {
		prof = "default"
	}
	path := os.Getenv("AWS_SHARED_CREDENTIALS_FILE")
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, ".aws", "credentials")
	}
	cr, err := readAWSCreds(path, prof)
	if err != nil {
		return cr, fmt.Errorf(i18n.T("kein AWS-Zugang: Access Key eintragen oder Profil „%s“ in %s anlegen (%v)"), prof, path, err)
	}
	return cr, nil
}

// readAWSCreds liest ein Profil aus der credentials-Datei (INI).
func readAWSCreds(path, profile string) (awsCreds, error) {
	f, err := os.Open(path)
	if err != nil {
		return awsCreds{}, err
	}
	defer f.Close()
	var cr awsCreds
	in := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || l[0] == '#' || l[0] == ';' {
			continue
		}
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			name := strings.TrimSpace(strings.TrimPrefix(l[1:len(l)-1], "profile "))
			in = name == profile
			continue
		}
		if !in {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "aws_access_key_id":
			cr.ID = v
		case "aws_secret_access_key":
			cr.Secret = v
		case "aws_session_token":
			cr.Token = v
		}
	}
	if cr.ID == "" || cr.Secret == "" {
		return cr, errors.New(i18n.T("Profil nicht gefunden"))
	}
	return cr, nil
}

type ec2Tag struct {
	Key   string `xml:"key"`
	Value string `xml:"value"`
}

type ec2Instance struct {
	ID       string   `xml:"instanceId"`
	State    string   `xml:"instanceState>name"`
	Private  string   `xml:"privateIpAddress"`
	Public   string   `xml:"ipAddress"`
	Platform string   `xml:"platform"`
	PlatDet  string   `xml:"platformDetails"`
	Type     string   `xml:"instanceType"`
	Zone     string   `xml:"placement>availabilityZone"`
	Tags     []ec2Tag `xml:"tagSet>item"`
	IPv6     string   `xml:"ipv6Address"`
}

type ec2Resp struct {
	Reservations []struct {
		Instances []ec2Instance `xml:"instancesSet>item"`
	} `xml:"reservationSet>item"`
	NextToken string `xml:"nextToken"`
}

type awsErr struct {
	Errors []struct {
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
	} `xml:"Errors>Error"`
}

func (c *client) aws(ctx context.Context) (Result, error) {
	var res Result
	cr, err := c.awsCreds()
	if err != nil {
		return res, err
	}
	for _, region := range c.src.RegionList() {
		items, err := c.ec2Region(ctx, cr, region)
		if err != nil {
			return res, fmt.Errorf("%s: %w", region, err)
		}
		for _, it := range items {
			if it.Host == "" {
				res.NoAddr = append(res.NoAddr, it)
			} else {
				res.Items = append(res.Items, it)
			}
		}
	}
	return res, nil
}

func (c *client) ec2Region(ctx context.Context, cr awsCreds, region string) ([]Item, error) {
	endpoint := "https://ec2." + region + ".amazonaws.com/"
	if c.src.URL != "" {
		endpoint = baseURL(c.src.URL, 0) + "/"
	}
	states := "running"
	if c.src.Stopped {
		states = "running,stopped"
	}
	var out []Item
	next := ""
	for page := 0; page < 200; page++ {
		form := url.Values{"Action": {"DescribeInstances"}, "Version": {"2016-11-15"}, "MaxResults": {"1000"},
			"Filter.1.Name": {"instance-state-name"}}
		for i, s := range strings.Split(states, ",") {
			form.Set(fmt.Sprintf("Filter.1.Value.%d", i+1), s)
		}
		if next != "" {
			form.Set("NextToken", next)
		}
		body := form.Encode()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=utf-8")
		req.Header.Set("User-Agent", "sshTermy")
		signV4(req, []byte(body), cr, region, "ec2", awsNow())
		var r ec2Resp
		err = c.do(req, func(b []byte) error { return xml.Unmarshal(b, &r) })
		if err != nil {
			var he *HTTPError
			if errors.As(err, &he) {
				var ae awsErr
				if xml.Unmarshal([]byte(he.Body), &ae) == nil && len(ae.Errors) > 0 {
					return nil, fmt.Errorf("%s: %s", ae.Errors[0].Code, ae.Errors[0].Message)
				}
			}
			return nil, err
		}
		for _, rs := range r.Reservations {
			for _, in := range rs.Instances {
				out = append(out, ec2Item(in, region, c.src.Private))
			}
		}
		if r.NextToken == "" {
			break
		}
		next = r.NextToken
	}
	return out, nil
}

func ec2Item(in ec2Instance, region string, private bool) Item {
	it := Item{Key: in.ID, Name: in.ID, Sub: region, State: in.State, Role: in.Type}
	var tags []string
	for _, t := range in.Tags {
		if t.Key == "Name" && strings.TrimSpace(t.Value) != "" {
			it.Name = strings.TrimSpace(t.Value)
			continue
		}
		if strings.HasPrefix(t.Key, "aws:") {
			continue
		}
		if t.Value != "" {
			tags = append(tags, t.Key+"="+t.Value)
		} else {
			tags = append(tags, t.Key)
		}
	}
	sort.Strings(tags)
	it.Tags = tags
	it.OS = in.PlatDet
	it.Windows = strings.EqualFold(in.Platform, "windows") || isWindows(in.PlatDet)
	pub := in.Public
	if pub == "" {
		pub = in.IPv6
	}
	it.Host = pub
	if (private && in.Private != "") || pub == "" {
		it.Host = in.Private
	}
	return it
}

// signV4 setzt Authorization, X-Amz-Date (und X-Amz-Security-Token) nach
// AWS Signature Version 4.
func signV4(req *http.Request, body []byte, cr awsCreds, region, service string, now time.Time) {
	now = now.UTC()
	amzDate := now.Format("20060102T150405Z")
	day := now.Format("20060102")
	req.Header.Set("X-Amz-Date", amzDate)
	if cr.Token != "" {
		req.Header.Set("X-Amz-Security-Token", cr.Token)
	}
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}
	// kanonische Kopfzeilen: host + alle gesetzten, klein und sortiert
	hdr := map[string]string{"host": host}
	for k, v := range req.Header {
		lk := strings.ToLower(k)
		if lk == "user-agent" || lk == "authorization" {
			continue
		}
		hdr[lk] = strings.Join(strings.Fields(strings.Join(v, ",")), " ")
	}
	names := make([]string, 0, len(hdr))
	for k := range hdr {
		names = append(names, k)
	}
	sort.Strings(names)
	var ch strings.Builder
	for _, k := range names {
		ch.WriteString(k + ":" + hdr[k] + "\n")
	}
	signed := strings.Join(names, ";")
	path := req.URL.EscapedPath()
	if path == "" {
		path = "/"
	}
	canon := strings.Join([]string{req.Method, path, canonQuery(req.URL.Query()), ch.String(), signed, hexSHA(body)}, "\n")
	scope := day + "/" + region + "/" + service + "/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hexSHA([]byte(canon))
	k := hmacSHA([]byte("AWS4"+cr.Secret), day)
	k = hmacSHA(k, region)
	k = hmacSHA(k, service)
	k = hmacSHA(k, "aws4_request")
	sig := hex.EncodeToString(hmacSHA(k, toSign))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+cr.ID+"/"+scope+", SignedHeaders="+signed+", Signature="+sig)
}

func canonQuery(q url.Values) string {
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		vs := append([]string(nil), q[k]...)
		sort.Strings(vs)
		for _, v := range vs {
			parts = append(parts, awsEscape(k)+"="+awsEscape(v))
		}
	}
	return strings.Join(parts, "&")
}

// awsEscape: RFC 3986 (Leerzeichen als %20, ~ unverändert).
func awsEscape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func hexSHA(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func hmacSHA(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}
