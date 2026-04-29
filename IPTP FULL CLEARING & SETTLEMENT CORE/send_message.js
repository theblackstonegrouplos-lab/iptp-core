const http = require('http');
const fs = require('fs');

// Read your IPTP message
const message = JSON.parse(fs.readFileSync('FULL-IPTP.json', 'utf8'));

const options = {
  hostname: 'localhost',
  port: 8081,
  path: '/iptp/clear',
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Content-Length': Buffer.byteLength(JSON.stringify(message))
  }
};

const req = http.request(options, (res) => {
  console.log(`Status: ${res.statusCode}`);
  console.log(`Headers:`, res.headers);
  
  let data = '';
  res.on('data', (chunk) => {
    data += chunk;
  });
  
  res.on('end', () => {
    console.log('Response:', data);
  });
});

req.on('error', (e) => {
  console.error(`Problem with request: ${e.message}`);
});

req.write(JSON.stringify(message));
req.end();
