<script lang="ts">
    let backendMessage = $state("")

    const apiUrl = import.meta.env.VITE_BACKEND_URL;

    async function onClick() {
        try {
            console.log("backend url:", apiUrl);
            const resp = await fetch(`${apiUrl}/`)
            const data = await resp.text()
            backendMessage = data
        } catch {
            backendMessage = "There was an error fetching!"
        }
    }
</script>

<style>
    main {
        width: 100%;
        display: flex;
        flex-direction: column;
        align-items: center;
    }
</style>

<main>
    <h1>
        Welcome to my awesome compose application
    </h1>
    <button onclick={onClick}>
        Click here to talk to the backend
    </button>
    <br>
    <div>
        The backend said:
        <br>
        {backendMessage}
    </div>
</main>