export default () => ({ 
    testStr: 'Test string',
    prevElement: null,
    onInit() {
        console.log("My header ...on init");
        let el = document.getElementById("BTN_Home");
        el.classList.add('bg_color__pink');
        this.prevElement = el;
    },
    onButtonClick(event) {
        
        event.preventDefault();
        console.log(`On button click...`);
        
        if (this.prevElement) {
            this.prevElement.classList.remove('bg_color__pink');
        }
        event.target.classList.add('bg_color__pink');
        this.prevElement = event.target;


    },
    async sendMessagetoServer() {
        const formData = new FormData(); 
        const myHeaders = new Headers();     

        myHeaders.append("Content-Type", "application/x-www-form-urlencoded");        
        formData.append("view_id", "appvw");
        formData.append("type", "click");
        formData.append("target", "ip");
        formData.append("data", "test");
        
        const myRequest = new Request("/app/state/change", {
            method: "POST",
            headers: myHeaders,
            body: new URLSearchParams(formData)
        });

        const response = await fetch(myRequest);
        if (!response.ok) {
            throw new Error(`Response status: ${response.status}`);
        }

        console.log("response: ", response);

        const json = await response.json();
        console.log(json); 
    }
})